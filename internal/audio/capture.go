package audio

import (
	"context"
	"errors"
)

// Sample rate required by Whisper.
const WhisperSampleRate = 16000

var (
	ErrDeviceNotFound    = errors.New("audio device not found")
	ErrDeviceBusy        = errors.New("audio device is busy")
	ErrDeviceDisconnect  = errors.New("audio device disconnected")
	ErrUnsupportedFormat = errors.New("unsupported audio format")
	ErrCaptureStopped    = errors.New("capture stopped")
)

// Format describes the audio format.
type Format struct {
	SampleRate int // Samples per second (must be 16000 for Whisper)
	Channels   int // Number of channels (1 for mono, 2 for stereo)
	BitDepth   int // Bits per sample (16 or 32)
}

// Capturer is the interface for audio capture backends.
type Capturer interface {
	// Open initializes the audio device.
	Open(device string, format Format) error

	// Start begins audio capture and sends samples to the provided channel.
	// Blocks until context is canceled or an error occurs.
	Start(ctx context.Context, samples chan<- []float32) error

	// Stop stops audio capture.
	Stop() error

	// Close releases all resources.
	Close() error

	// Device returns the current device name.
	Device() string

	// Format returns the current audio format.
	Format() Format
}

// Backend represents the audio backend type.
type Backend string

const (
	BackendPipeWire   Backend = "pipewire"
	BackendPulseAudio Backend = "pulseaudio"
	BackendALSA       Backend = "alsa"
)

// NewCapturer creates a new audio capturer for the specified backend.
func NewCapturer(backend Backend) (Capturer, error) {
	switch backend {
	case BackendPipeWire:
		return NewPipeWireCapturer(), nil
	case BackendPulseAudio:
		// PulseAudio can often work through PipeWire's compatibility layer
		return NewPipeWireCapturer(), nil
	case BackendALSA:
		return nil, errors.New("ALSA backend not yet implemented")
	default:
		return nil, errors.New("unknown audio backend: " + string(backend))
	}
}

// int16BytesToFloat32 converts int16 bytes to float32 samples.
func int16BytesToFloat32(bytes []byte) []float32 {
	samples := make([]float32, len(bytes)/2)
	for i := range samples {
		val := int16(bytes[i*2]) | int16(bytes[i*2+1])<<8
		samples[i] = float32(val) / 32767.0
	}
	return samples
}
