//go:build !whisper

package whisper

import (
	"context"
	"errors"

	"github.com/ceedon/mumble/internal/config"
)

// ErrWhisperNotAvailable is returned when whisper.cpp bindings are not compiled in.
var ErrWhisperNotAvailable = errors.New("whisper.cpp not available: rebuild with 'go build -tags whisper' after installing whisper.cpp")

// WhisperTranscriber is a stub when whisper.cpp is not available.
type WhisperTranscriber struct{}

// NewTranscriber returns a stub transcriber when whisper.cpp is not available.
func NewTranscriber(opts Options) *WhisperTranscriber {
	return &WhisperTranscriber{}
}

// NewTranscriberFromConfig returns a stub transcriber when whisper.cpp is not available.
func NewTranscriberFromConfig(cfg *config.WhisperConfig) *WhisperTranscriber {
	return &WhisperTranscriber{}
}

func (t *WhisperTranscriber) Load(modelPath string) error {
	return ErrWhisperNotAvailable
}

func (t *WhisperTranscriber) Transcribe(ctx context.Context, samples []float32) (*Result, error) {
	return nil, ErrWhisperNotAvailable
}

func (t *WhisperTranscriber) TranscribeWithLanguage(ctx context.Context, samples []float32, language string) (*Result, error) {
	return nil, ErrWhisperNotAvailable
}

func (t *WhisperTranscriber) Close() error {
	return nil
}

func (t *WhisperTranscriber) IsLoaded() bool {
	return false
}

func (t *WhisperTranscriber) ModelPath() string {
	return ""
}

func (t *WhisperTranscriber) IsMultilingual() bool {
	return false
}

func (t *WhisperTranscriber) Languages() []string {
	return nil
}
