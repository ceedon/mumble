package output

import (
	"fmt"
	"io"
	"sync"

	"github.com/ceedon/mumble/internal/config"
	"github.com/ceedon/mumble/internal/whisper"
)

// Writer handles transcription output.
type Writer struct {
	mu        sync.Mutex
	file      *RotatingFile
	formatter Formatter
	writers   []io.Writer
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

// AddWriter adds an additional output destination (e.g., stdout).
func (w *Writer) AddWriter(writer io.Writer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writers = append(w.writers, writer)
}

// Write writes a transcription result to all outputs.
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

	// Write to file
	if _, err := w.file.Write(data); err != nil {
		return fmt.Errorf("file write error: %w", err)
	}

	// Write to additional writers
	for _, writer := range w.writers {
		writer.Write(data)
	}

	return nil
}

// Sync flushes data to disk.
func (w *Writer) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Sync()
}

// Close closes the writer.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Close()
}

// Path returns the current output file path.
func (w *Writer) Path() string {
	return w.file.Path()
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

// MultiWriter writes to multiple destinations.
type MultiWriter struct {
	writers []io.Writer
}

// NewMultiWriter creates a writer that writes to multiple destinations.
func NewMultiWriter(writers ...io.Writer) *MultiWriter {
	return &MultiWriter{writers: writers}
}

func (m *MultiWriter) Write(p []byte) (n int, err error) {
	for _, w := range m.writers {
		n, err = w.Write(p)
		if err != nil {
			return
		}
	}
	return len(p), nil
}
