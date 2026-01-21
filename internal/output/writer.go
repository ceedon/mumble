package output

import (
	"fmt"
	"sync"

	"github.com/ceedon/mumble/internal/config"
	"github.com/ceedon/mumble/internal/whisper"
)

// Writer handles transcription output.
type Writer struct {
	mu        sync.Mutex
	file      *RotatingFile
	formatter Formatter
}

// NewWriter creates a new output writer from config.
func NewWriter(cfg *config.OutputConfig, logPath string) *Writer {
	file := NewRotatingFile(
		logPath,
		Rotation(cfg.FileRotation),
		cfg.MaxFileSizeMB,
	)

	formatter := NewFormatter(
		Format(cfg.LogFormat),
		cfg.IncludeTimestamps,
	)

	return &Writer{
		file:      file,
		formatter: formatter,
	}
}

// Write writes a transcription result to the output file.
func (w *Writer) Write(result *whisper.Result) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	data, err := w.formatter.Format(result)
	if err != nil {
		return fmt.Errorf("format error: %w", err)
	}

	if data == nil || len(data) == 0 {
		return nil
	}

	if _, err := w.file.Write(data); err != nil {
		return fmt.Errorf("file write error: %w", err)
	}

	return nil
}

// Close closes the writer.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Close()
}

// ResultHandler returns a function suitable for use with Pipeline.SetResultHandler.
func (w *Writer) ResultHandler() func(*whisper.Result) {
	return func(result *whisper.Result) {
		if err := w.Write(result); err != nil {
			// Log error but don't stop processing
			fmt.Printf("Output error: %v\n", err)
		}
	}
}
