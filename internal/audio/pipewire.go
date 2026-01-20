package audio

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// PipeWireCapturer implements audio capture via PipeWire using the parec command.
// This uses PulseAudio's compatibility layer which works with PipeWire on modern Linux.
type PipeWireCapturer struct {
	mu      sync.Mutex
	device  string
	format  Format
	running bool
	stopCh  chan struct{}

	// Subprocess management
	cmd    *exec.Cmd
	stdout io.ReadCloser
	wg     sync.WaitGroup
}

// NewPipeWireCapturer creates a new PipeWire audio capturer.
func NewPipeWireCapturer() *PipeWireCapturer {
	return &PipeWireCapturer{}
}

// Open initializes the capturer and validates the device.
func (c *PipeWireCapturer) Open(device string, format Format) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return errors.New("capturer already running")
	}

	// Validate format
	if format.SampleRate != WhisperSampleRate {
		return ErrUnsupportedFormat
	}

	// Check if parec is available
	if _, err := exec.LookPath("parec"); err != nil {
		return fmt.Errorf("parec not found: install pulseaudio-utils package: %w", err)
	}

	// Validate device exists (unless using default)
	if device != "" && device != "default" {
		devices, err := ListDevices()
		if err != nil {
			return fmt.Errorf("failed to list devices: %w", err)
		}

		found := false
		for _, d := range devices {
			if d == device {
				found = true
				break
			}
		}
		if !found {
			return ErrDeviceNotFound
		}
	}

	c.device = device
	c.format = format
	c.stopCh = make(chan struct{})

	return nil
}

// Start begins audio capture and sends samples to the provided channel.
func (c *PipeWireCapturer) Start(ctx context.Context, samples chan<- []float32) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return errors.New("capture already started")
	}
	c.running = true
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
	}()

	// Reconnection parameters
	const (
		maxRetries     = 5
		initialBackoff = 100 * time.Millisecond
		maxBackoff     = 5 * time.Second
	)

	retries := 0
	backoff := initialBackoff

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stopCh:
			return ErrCaptureStopped
		default:
		}

		err := c.runCapture(ctx, samples)

		// Check if we should stop
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stopCh:
			return ErrCaptureStopped
		default:
		}

		if err != nil {
			retries++
			if retries > maxRetries {
				return fmt.Errorf("%w: max retries exceeded: %v", ErrDeviceDisconnect, err)
			}

			// Exponential backoff
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-c.stopCh:
				return ErrCaptureStopped
			case <-time.After(backoff):
			}

			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
			continue
		}

		// Reset on successful capture
		retries = 0
		backoff = initialBackoff
	}
}

// Latency settings for real-time dictation
const (
	// Target latency in milliseconds - low enough for responsive dictation
	// but high enough to avoid buffer underruns
	TargetLatencyMs = 20

	// Process time per request in milliseconds
	ProcessTimeMs = 10
)

// runCapture runs a single capture session with parec.
func (c *PipeWireCapturer) runCapture(ctx context.Context, samples chan<- []float32) error {
	// Build parec command with low-latency settings
	args := []string{
		"--format=s16le",
		fmt.Sprintf("--rate=%d", c.format.SampleRate),
		fmt.Sprintf("--channels=%d", c.format.Channels),
		fmt.Sprintf("--latency-msec=%d", TargetLatencyMs),
		fmt.Sprintf("--process-time-msec=%d", ProcessTimeMs),
	}

	// Add device if specified
	c.mu.Lock()
	device := c.device
	c.mu.Unlock()

	if device != "" && device != "default" {
		args = append(args, "--device="+device)
	}

	cmd := exec.CommandContext(ctx, "parec", args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	c.mu.Lock()
	c.cmd = cmd
	c.stdout = stdout
	c.mu.Unlock()

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start parec: %w", err)
	}

	// Read audio data in a goroutine
	errCh := make(chan error, 1)
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		errCh <- c.readAudioData(stdout, samples)
	}()

	// Wait for command to finish or error from reader
	var cmdErr error
	select {
	case <-ctx.Done():
		c.killProcess()
		cmdErr = ctx.Err()
	case <-c.stopCh:
		c.killProcess()
		cmdErr = ErrCaptureStopped
	case err := <-errCh:
		cmdErr = err
	}

	// Wait for reader goroutine
	c.wg.Wait()

	// Wait for process to exit
	if waitErr := cmd.Wait(); waitErr != nil && cmdErr == nil {
		cmdErr = waitErr
	}

	c.mu.Lock()
	c.cmd = nil
	c.stdout = nil
	c.mu.Unlock()

	return cmdErr
}

// readAudioData reads raw audio bytes and converts to float32 samples.
func (c *PipeWireCapturer) readAudioData(r io.Reader, samples chan<- []float32) error {
	// Read in small chunks for low latency
	// 20ms at 16kHz mono 16-bit = 320 samples = 640 bytes
	// Use 1280 bytes (40ms) to balance latency vs syscall overhead
	buf := make([]byte, 1280)

	for {
		n, err := r.Read(buf)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		if n == 0 {
			continue
		}

		// Ensure we have an even number of bytes (16-bit samples)
		if n%2 != 0 {
			n--
		}

		// Convert bytes to float32 samples
		floatSamples := int16BytesToFloat32(buf[:n])

		// Send to channel (non-blocking with select to check for stop)
		select {
		case samples <- floatSamples:
		case <-c.stopCh:
			return ErrCaptureStopped
		}
	}
}

// killProcess safely terminates the parec subprocess.
func (c *PipeWireCapturer) killProcess() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cmd != nil && c.cmd.Process != nil {
		c.cmd.Process.Kill()
	}
}

// Stop stops audio capture.
func (c *PipeWireCapturer) Stop() error {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return nil
	}

	// Signal stop
	select {
	case <-c.stopCh:
		// Already closed
	default:
		close(c.stopCh)
	}
	c.mu.Unlock()

	// Kill subprocess
	c.killProcess()

	return nil
}

// Close releases all resources.
func (c *PipeWireCapturer) Close() error {
	c.Stop()

	c.mu.Lock()
	defer c.mu.Unlock()

	// Wait for goroutines
	c.wg.Wait()

	return nil
}

// Device returns the current device name.
func (c *PipeWireCapturer) Device() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.device
}

// Format returns the current audio format.
func (c *PipeWireCapturer) Format() Format {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.format
}

// ListDevices returns available audio input devices.
// Uses pactl which works with both PulseAudio and PipeWire (via compatibility layer).
func ListDevices() ([]string, error) {
	// Check if pactl is available
	if _, err := exec.LookPath("pactl"); err != nil {
		// Graceful fallback
		return []string{"default"}, nil
	}

	cmd := exec.Command("pactl", "list", "sources", "short")
	output, err := cmd.Output()
	if err != nil {
		// Graceful fallback
		return []string{"default"}, nil
	}

	var devices []string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		name := fields[1]

		// Filter out monitor sources (output device monitors)
		// These typically have ".monitor" suffix
		if strings.Contains(name, ".monitor") {
			continue
		}

		devices = append(devices, name)
	}

	// Always include default as an option
	if len(devices) == 0 {
		devices = []string{"default"}
	}

	return devices, nil
}

// CheckDependencies verifies that required audio tools are available.
func CheckDependencies() error {
	if _, err := exec.LookPath("parec"); err != nil {
		return fmt.Errorf("parec not found: please install pulseaudio-utils package")
	}
	return nil
}
