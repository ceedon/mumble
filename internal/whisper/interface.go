package whisper

import (
	"context"
	"errors"
)

var (
	ErrNotInitialized = errors.New("transcriber not initialized")
	ErrBusy           = errors.New("transcriber is busy")
)

// Transcriber is the interface for speech-to-text engines.
type Transcriber interface {
	// Load loads a Whisper model from the given path.
	Load(modelPath string) error

	// Transcribe converts audio samples to text.
	// samples must be 16kHz mono float32 audio.
	Transcribe(ctx context.Context, samples []float32) (*Result, error)

	// TranscribeWithLanguage transcribes with a specific language hint.
	TranscribeWithLanguage(ctx context.Context, samples []float32, language string) (*Result, error)

	// Close releases model resources.
	Close() error

	// IsLoaded returns true if a model is loaded.
	IsLoaded() bool
}

// Options configures the transcriber behavior.
type Options struct {
	Language    string  // Language code or "auto" for detection
	Threads     int     // Number of threads (0 = auto)
	Translate   bool    // Translate to English
	NoContext   bool    // Don't use previous context
	SpeedUp     bool    // Speed up audio 2x (reduces accuracy)
	Temperature float32 // Sampling temperature (0.0 = greedy)
}

// DefaultOptions returns sensible default options.
func DefaultOptions() Options {
	return Options{
		Language:    "auto",
		Threads:     4,
		Translate:   false,
		NoContext:   false,
		SpeedUp:     false,
		Temperature: 0.0,
	}
}
