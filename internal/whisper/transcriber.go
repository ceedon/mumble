package whisper

import (
	"context"
	"errors"
	"sync"

	"github.com/ceedon/mumble/internal/config"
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
	Language  string // Language code or "auto" for detection
	Threads   int    // Number of threads (0 = auto)
	Translate bool   // Translate to English
	NoContext bool   // Don't use previous context
	SpeedUp   bool   // Speed up audio 2x (reduces accuracy)
}

// DefaultOptions returns sensible default options.
func DefaultOptions() Options {
	return Options{
		Language:  "auto",
		Threads:   4,
		Translate: false,
		NoContext: false,
		SpeedUp:   false,
	}
}

// WhisperTranscriber implements Transcriber using whisper.cpp.
type WhisperTranscriber struct {
	mu        sync.Mutex
	modelPath string
	loaded    bool
	options   Options

	// TODO: Add whisper.cpp context handle when CGO bindings are added
	// ctx *whisper.Context
}

// NewTranscriber creates a new Whisper transcriber.
func NewTranscriber(opts Options) *WhisperTranscriber {
	return &WhisperTranscriber{
		options: opts,
	}
}

// NewTranscriberFromConfig creates a transcriber from config.
func NewTranscriberFromConfig(cfg *config.WhisperConfig) *WhisperTranscriber {
	return NewTranscriber(Options{
		Language: cfg.Language,
		Threads:  cfg.Threads,
	})
}

// Load loads a Whisper model.
func (t *WhisperTranscriber) Load(modelPath string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.loaded {
		return errors.New("model already loaded")
	}

	expandedPath := config.ExpandPath(modelPath)

	// Validate model file exists
	if err := ValidateModel(expandedPath); err != nil {
		return err
	}

	// TODO: Initialize whisper.cpp context
	// This requires CGO bindings to whisper.cpp
	// Example with github.com/ggerganov/whisper.cpp/bindings/go:
	//
	// ctx, err := whisper.New(expandedPath)
	// if err != nil {
	//     return fmt.Errorf("failed to load model: %w", err)
	// }
	// t.ctx = ctx

	t.modelPath = expandedPath
	t.loaded = true

	return nil
}

// Transcribe converts audio samples to text.
func (t *WhisperTranscriber) Transcribe(ctx context.Context, samples []float32) (*Result, error) {
	return t.TranscribeWithLanguage(ctx, samples, t.options.Language)
}

// TranscribeWithLanguage transcribes with a specific language.
func (t *WhisperTranscriber) TranscribeWithLanguage(ctx context.Context, samples []float32, language string) (*Result, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.loaded {
		return nil, ErrNotInitialized
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// TODO: Implement actual transcription using whisper.cpp
	// Example implementation:
	//
	// params := whisper.DefaultParams(whisper.SamplingGreedy)
	// params.SetLanguage(language)
	// params.SetThreads(t.options.Threads)
	// params.SetTranslate(t.options.Translate)
	//
	// if err := t.ctx.Process(samples, params, nil); err != nil {
	//     return nil, fmt.Errorf("transcription failed: %w", err)
	// }
	//
	// var segments []Segment
	// for i := 0; i < t.ctx.NumSegments(); i++ {
	//     segments = append(segments, Segment{
	//         Text:  t.ctx.SegmentText(i),
	//         Start: t.ctx.SegmentStart(i),
	//         End:   t.ctx.SegmentEnd(i),
	//     })
	// }
	//
	// return NewResult(fullText, segments, detectedLanguage), nil

	// Stub: return empty result
	return NewResult("", nil, language), nil
}

// Close releases model resources.
func (t *WhisperTranscriber) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.loaded {
		return nil
	}

	// TODO: Close whisper.cpp context
	// t.ctx.Close()

	t.loaded = false
	t.modelPath = ""

	return nil
}

// IsLoaded returns true if a model is loaded.
func (t *WhisperTranscriber) IsLoaded() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.loaded
}

// ModelPath returns the loaded model path.
func (t *WhisperTranscriber) ModelPath() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.modelPath
}

// MockTranscriber is a test implementation that returns canned responses.
type MockTranscriber struct {
	mu        sync.Mutex
	loaded    bool
	responses []string
	index     int
}

// NewMockTranscriber creates a mock transcriber for testing.
func NewMockTranscriber(responses []string) *MockTranscriber {
	return &MockTranscriber{
		responses: responses,
	}
}

func (m *MockTranscriber) Load(modelPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loaded = true
	return nil
}

func (m *MockTranscriber) Transcribe(ctx context.Context, samples []float32) (*Result, error) {
	return m.TranscribeWithLanguage(ctx, samples, "en")
}

func (m *MockTranscriber) TranscribeWithLanguage(ctx context.Context, samples []float32, language string) (*Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.loaded {
		return nil, ErrNotInitialized
	}

	if len(m.responses) == 0 {
		return NewResult("", nil, language), nil
	}

	text := m.responses[m.index%len(m.responses)]
	m.index++

	return NewResult(text, nil, language), nil
}

func (m *MockTranscriber) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loaded = false
	return nil
}

func (m *MockTranscriber) IsLoaded() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loaded
}
