//go:build whisper

package whisper

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/ceedon/mumble/internal/config"
	whisper "github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
)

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
