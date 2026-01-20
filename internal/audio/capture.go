package audio

import (
	"context"
	"errors"
	"io"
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

// DefaultFormat returns the format required by Whisper.
func DefaultFormat() Format {
	return Format{
		SampleRate: WhisperSampleRate,
		Channels:   1,
		BitDepth:   16,
	}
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

// Reader wraps a Capturer as an io.Reader for compatibility.
type Reader struct {
	capturer Capturer
	samples  chan []float32
	buffer   []byte
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewReader creates a Reader from a Capturer.
func NewReader(c Capturer) *Reader {
	ctx, cancel := context.WithCancel(context.Background())
	return &Reader{
		capturer: c,
		samples:  make(chan []float32, 16),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Read implements io.Reader.
func (r *Reader) Read(p []byte) (n int, err error) {
	// If we have leftover bytes from a previous read, use those first
	if len(r.buffer) > 0 {
		n = copy(p, r.buffer)
		r.buffer = r.buffer[n:]
		return n, nil
	}

	select {
	case <-r.ctx.Done():
		return 0, io.EOF
	case samples, ok := <-r.samples:
		if !ok {
			return 0, io.EOF
		}
		// Convert float32 samples to int16 bytes
		r.buffer = float32ToInt16Bytes(samples)
		n = copy(p, r.buffer)
		r.buffer = r.buffer[n:]
		return n, nil
	}
}

// Close stops the reader.
func (r *Reader) Close() error {
	r.cancel()
	return nil
}

// float32ToInt16Bytes converts float32 samples [-1.0, 1.0] to int16 bytes.
func float32ToInt16Bytes(samples []float32) []byte {
	bytes := make([]byte, len(samples)*2)
	for i, s := range samples {
		// Clamp to [-1.0, 1.0]
		if s > 1.0 {
			s = 1.0
		} else if s < -1.0 {
			s = -1.0
		}
		// Convert to int16
		val := int16(s * 32767)
		// Little-endian
		bytes[i*2] = byte(val)
		bytes[i*2+1] = byte(val >> 8)
	}
	return bytes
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
