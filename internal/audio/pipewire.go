package audio

import (
	"context"
	"errors"
	"sync"
)

// PipeWireCapturer implements audio capture via PipeWire.
// PipeWire is the modern audio/video server for Linux, providing
// low-latency capture with broad compatibility (including PulseAudio apps).
type PipeWireCapturer struct {
	mu      sync.Mutex
	device  string
	format  Format
	running bool
	stopCh  chan struct{}
}

// NewPipeWireCapturer creates a new PipeWire audio capturer.
func NewPipeWireCapturer() *PipeWireCapturer {
	return &PipeWireCapturer{}
}

// Open initializes the PipeWire connection and audio stream.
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

	c.device = device
	c.format = format
	c.stopCh = make(chan struct{})

	// TODO: Initialize PipeWire connection
	// This requires CGO bindings to libpipewire or using pw-record subprocess.
	// For now, this is a stub that will be implemented when we add the actual
	// PipeWire integration.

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

	// TODO: Implement actual PipeWire capture loop
	// The implementation would:
	// 1. Create a PipeWire stream for audio capture
	// 2. Set up the stream to capture from the specified device
	// 3. Read audio buffers and convert to float32
	// 4. Send to the samples channel
	//
	// Options for implementation:
	// a) CGO bindings to libpipewire (most efficient)
	// b) Subprocess using pw-record (simpler, slightly higher latency)
	// c) Use pipewire-pulse compatibility and pulseaudio-go library

	// For now, just wait for stop signal
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.stopCh:
		return ErrCaptureStopped
	}
}

// Stop stops audio capture.
func (c *PipeWireCapturer) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return nil
	}

	close(c.stopCh)
	return nil
}

// Close releases all PipeWire resources.
func (c *PipeWireCapturer) Close() error {
	c.Stop()

	c.mu.Lock()
	defer c.mu.Unlock()

	// TODO: Clean up PipeWire connection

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

// ListDevices returns available PipeWire audio input devices.
func ListDevices() ([]string, error) {
	// TODO: Implement device enumeration
	// This could use pw-cli or pactl (via PulseAudio compat) to list devices
	return []string{"default"}, nil
}
