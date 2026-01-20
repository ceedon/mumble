package whisper

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ceedon/mumble/internal/config"
	whisper "github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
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
	Language    string // Language code or "auto" for detection
	Threads     int    // Number of threads (0 = auto)
	Translate   bool   // Translate to English
	NoContext   bool   // Don't use previous context
	SpeedUp     bool   // Speed up audio 2x (reduces accuracy)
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

// WhisperTranscriber implements Transcriber using whisper.cpp.
type WhisperTranscriber struct {
	mu        sync.Mutex
	modelPath string
	loaded    bool
	options   Options

	// whisper.cpp model and context
	model whisper.Model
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

	// Load the whisper model
	model, err := whisper.New(expandedPath)
	if err != nil {
		return fmt.Errorf("failed to load whisper model: %w", err)
	}

	t.model = model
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

	// Create a new context for this transcription
	wctx, err := t.model.NewContext()
	if err != nil {
		return nil, fmt.Errorf("failed to create whisper context: %w", err)
	}

	// Configure the context
	if language != "" && language != "auto" {
		if err := wctx.SetLanguage(language); err != nil {
			// If language setting fails, continue with auto-detect
			language = "auto"
		}
	}

	if t.options.Threads > 0 {
		wctx.SetThreads(uint(t.options.Threads))
	}

	wctx.SetTranslate(t.options.Translate)

	// Collect segments during processing
	var segments []Segment
	var detectedLang string

	// Process the audio
	err = wctx.Process(
		samples,
		// Encoder begin callback - check for cancellation
		func() bool {
			select {
			case <-ctx.Done():
				return false // Stop processing
			default:
				return true // Continue
			}
		},
		// Segment callback - collect transcribed segments
		func(seg whisper.Segment) {
			segments = append(segments, Segment{
				Text:  seg.Text,
				Start: seg.Start,
				End:   seg.End,
			})
		},
		// Progress callback - check for cancellation
		func(progress int) {
			// Could log progress here if needed
		},
	)

	if err != nil {
		// Check if it was a cancellation
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		return nil, fmt.Errorf("transcription failed: %w", err)
	}

	// Get detected language if available
	detectedLang = wctx.Language()
	if detectedLang == "" {
		detectedLang = language
	}

	// Build full text from segments
	var fullText string
	for i, seg := range segments {
		if i > 0 {
			fullText += " "
		}
		fullText += seg.Text
	}

	return NewResult(fullText, segments, detectedLang), nil
}

// Close releases model resources.
func (t *WhisperTranscriber) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.loaded {
		return nil
	}

	if t.model != nil {
		t.model.Close()
		t.model = nil
	}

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

// IsMultilingual returns true if the loaded model supports multiple languages.
func (t *WhisperTranscriber) IsMultilingual() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.loaded || t.model == nil {
		return false
	}
	return t.model.IsMultilingual()
}

// Languages returns the languages supported by the loaded model.
func (t *WhisperTranscriber) Languages() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.loaded || t.model == nil {
		return nil
	}
	return t.model.Languages()
}

// MockTranscriber is a test implementation that returns canned responses.
type MockTranscriber struct {
	mu           sync.Mutex
	loaded       bool
	responses    []string
	index        int
	ProcessDelay time.Duration // Simulated processing time
}

// NewMockTranscriber creates a mock transcriber for testing.
func NewMockTranscriber(responses []string) *MockTranscriber {
	return &MockTranscriber{
		responses:    responses,
		ProcessDelay: 100 * time.Millisecond,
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

	// Simulate processing time
	if m.ProcessDelay > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(m.ProcessDelay):
		}
	}

	if len(m.responses) == 0 {
		return NewResult("", nil, language), nil
	}

	text := m.responses[m.index%len(m.responses)]
	m.index++

	// Create a segment for the mock response
	duration := time.Duration(len(samples)) * time.Second / 16000
	segments := []Segment{
		{
			Text:  text,
			Start: 0,
			End:   duration,
		},
	}

	return NewResult(text, segments, language), nil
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
