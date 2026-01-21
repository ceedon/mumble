package output

import (
	"encoding/json"
	"fmt"

	"github.com/ceedon/mumble/internal/whisper"
)

// Format represents an output format type.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

// Formatter converts transcription results to output format.
type Formatter interface {
	Format(result *whisper.Result) ([]byte, error)
}

// NewFormatter creates a formatter for the specified format.
func NewFormatter(format Format, includeTimestamps bool) Formatter {
	switch format {
	case FormatJSON:
		return &JSONFormatter{}
	default:
		return &TextFormatter{IncludeTimestamps: includeTimestamps}
	}
}

// TextFormatter outputs plain text with optional timestamps.
type TextFormatter struct {
	IncludeTimestamps bool
}

func (f *TextFormatter) Format(result *whisper.Result) ([]byte, error) {
	if result.Text == "" {
		return nil, nil
	}

	var output string
	if f.IncludeTimestamps {
		ts := result.ProcessedAt.Format("2006-01-02 15:04:05")
		output = fmt.Sprintf("[%s] %s\n", ts, result.Text)
	} else {
		output = result.Text + "\n"
	}

	return []byte(output), nil
}

// JSONFormatter outputs JSON format.
type JSONFormatter struct{}

func (f *JSONFormatter) Format(result *whisper.Result) ([]byte, error) {
	if result.Text == "" {
		return nil, nil
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	return append(data, '\n'), nil
}
