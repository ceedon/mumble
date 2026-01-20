package audio

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// hasAudioSystem returns true if PulseAudio/PipeWire tools are available.
func hasAudioSystem() bool {
	_, err := exec.LookPath("pactl")
	return err == nil
}

// hasParec returns true if parec is available.
func hasParec() bool {
	_, err := exec.LookPath("parec")
	return err == nil
}

func TestListDevices(t *testing.T) {
	if !hasAudioSystem() {
		t.Skip("pactl not available, skipping device enumeration test")
	}

	devices, err := ListDevices()
	if err != nil {
		t.Fatalf("ListDevices failed: %v", err)
	}

	if len(devices) == 0 {
		t.Error("expected at least one device (default)")
	}

	// Log devices for debugging
	t.Logf("Found %d audio input devices:", len(devices))
	for _, d := range devices {
		t.Logf("  - %s", d)
	}

	// Should not include monitor sources
	for _, d := range devices {
		if d != "default" && containsMonitor(d) {
			t.Errorf("device list should not include monitors: %s", d)
		}
	}
}

func containsMonitor(s string) bool {
	return len(s) > 8 && s[len(s)-8:] == ".monitor"
}

func TestListDevices_GracefulFallback(t *testing.T) {
	// Even if pactl fails, we should get "default"
	devices, err := ListDevices()
	if err != nil {
		t.Fatalf("ListDevices should not return error: %v", err)
	}

	found := false
	for _, d := range devices {
		if d == "default" {
			found = true
			break
		}
	}
	if !found && len(devices) == 0 {
		t.Error("should return at least 'default' device")
	}
}

func TestCheckDependencies(t *testing.T) {
	err := CheckDependencies()
	if hasParec() && err != nil {
		t.Errorf("CheckDependencies failed but parec is available: %v", err)
	}
	if !hasParec() && err == nil {
		t.Error("CheckDependencies should fail when parec is not available")
	}
}

func TestPipeWireCapturer_Open(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping Open test")
	}

	c := NewPipeWireCapturer()

	// Valid open
	err := c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	if c.Device() != "default" {
		t.Errorf("expected device 'default', got '%s'", c.Device())
	}

	format := c.Format()
	if format.SampleRate != WhisperSampleRate {
		t.Errorf("expected sample rate %d, got %d", WhisperSampleRate, format.SampleRate)
	}

	// Clean up
	c.Close()
}

func TestPipeWireCapturer_OpenInvalidFormat(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping format test")
	}

	c := NewPipeWireCapturer()

	// Invalid sample rate
	badFormat := Format{
		SampleRate: 44100, // Not 16000
		Channels:   1,
		BitDepth:   16,
	}

	err := c.Open("default", badFormat)
	if err != ErrUnsupportedFormat {
		t.Errorf("expected ErrUnsupportedFormat, got %v", err)
	}
}

func TestPipeWireCapturer_OpenInvalidDevice(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping device test")
	}

	c := NewPipeWireCapturer()

	err := c.Open("nonexistent_device_12345", DefaultFormat())
	if err != ErrDeviceNotFound {
		t.Errorf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestPipeWireCapturer_StartStop(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping start/stop test")
	}

	c := NewPipeWireCapturer()

	err := c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer c.Close()

	samples := make(chan []float32, 100)
	ctx, cancel := context.WithCancel(context.Background())

	// Start capture in goroutine
	errCh := make(chan error, 1)
	go func() {
		errCh <- c.Start(ctx, samples)
	}()

	// Let it run briefly
	time.Sleep(100 * time.Millisecond)

	// Stop via context cancellation
	cancel()

	// Wait for Start to return
	select {
	case err := <-errCh:
		if err != nil && err != context.Canceled {
			t.Errorf("unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("Start did not return after cancel")
	}
}

func TestPipeWireCapturer_CaptureData(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping capture test")
	}

	// This test requires a live audio environment with a working microphone
	// Skip in CI environments
	if testing.Short() {
		t.Skip("skipping live audio capture test in short mode")
	}

	c := NewPipeWireCapturer()

	err := c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer c.Close()

	samples := make(chan []float32, 100)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Start capture in goroutine
	errCh := make(chan error, 1)
	go func() {
		errCh <- c.Start(ctx, samples)
	}()

	// Collect samples for ~1 second
	var totalSamples int
	timeout := time.After(1 * time.Second)

loop:
	for {
		select {
		case s := <-samples:
			totalSamples += len(s)
		case <-timeout:
			break loop
		case err := <-errCh:
			if err != nil && err != context.DeadlineExceeded {
				t.Logf("Capture ended with: %v", err)
			}
			break loop
		}
	}

	// If no samples were captured, this might be a test environment
	// without active audio input - skip rather than fail
	if totalSamples == 0 {
		t.Skip("no audio samples received - audio hardware may not be available or producing sound")
	}

	// At 16kHz, 1 second should give us ~16000 samples
	// Allow for significant variance due to timing and buffering
	minExpected := 8000  // At least 500ms worth
	maxExpected := 24000 // At most 1.5s worth

	if totalSamples < minExpected {
		t.Errorf("captured too few samples: %d (expected at least %d)", totalSamples, minExpected)
	}
	if totalSamples > maxExpected {
		t.Errorf("captured too many samples: %d (expected at most %d)", totalSamples, maxExpected)
	}

	t.Logf("Captured %d samples in ~1s (expected ~16000)", totalSamples)
}

func TestPipeWireCapturer_StopMethod(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping stop method test")
	}

	c := NewPipeWireCapturer()

	err := c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer c.Close()

	samples := make(chan []float32, 100)
	ctx := context.Background()

	// Start capture
	errCh := make(chan error, 1)
	go func() {
		errCh <- c.Start(ctx, samples)
	}()

	// Let it run briefly
	time.Sleep(100 * time.Millisecond)

	// Stop via Stop method
	c.Stop()

	// Wait for Start to return
	select {
	case err := <-errCh:
		if err != nil && err != ErrCaptureStopped {
			t.Errorf("expected ErrCaptureStopped, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("Start did not return after Stop")
	}
}

func TestPipeWireCapturer_DoubleStart(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping double start test")
	}

	c := NewPipeWireCapturer()

	err := c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer c.Close()

	samples := make(chan []float32, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start capture
	go func() {
		c.Start(ctx, samples)
	}()

	// Wait for it to start
	time.Sleep(50 * time.Millisecond)

	// Try to start again
	err = c.Start(ctx, samples)
	if err == nil {
		t.Error("expected error when starting twice")
	}
}

func TestPipeWireCapturer_StopWhenNotRunning(t *testing.T) {
	c := NewPipeWireCapturer()

	// Stop without starting should not error
	err := c.Stop()
	if err != nil {
		t.Errorf("Stop on non-running capturer should not error: %v", err)
	}
}

func TestPipeWireCapturer_CloseWithoutOpen(t *testing.T) {
	c := NewPipeWireCapturer()

	// Close without opening should not error
	err := c.Close()
	if err != nil {
		t.Errorf("Close without open should not error: %v", err)
	}
}

func TestPipeWireCapturer_ReopenAfterClose(t *testing.T) {
	if !hasParec() {
		t.Skip("parec not available, skipping reopen test")
	}

	c := NewPipeWireCapturer()

	// First open
	err := c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("First Open failed: %v", err)
	}

	// Close
	c.Close()

	// Reopen
	err = c.Open("default", DefaultFormat())
	if err != nil {
		t.Fatalf("Reopen failed: %v", err)
	}

	c.Close()
}
