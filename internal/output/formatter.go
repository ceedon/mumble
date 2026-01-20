package output

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ceedon/mumble/internal/whisper"
)

// Format represents an output format type.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
	FormatSRT  Format = "srt"
	FormatVTT  Format = "vtt"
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
	case FormatSRT:
		return &SRTFormatter{}
	case FormatVTT:
		return &VTTFormatter{}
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

// SRTFormatter outputs SRT subtitle format.
type SRTFormatter struct {
	counter int
}

func (f *SRTFormatter) Format(result *whisper.Result) ([]byte, error) {
	if len(result.Segments) == 0 && result.Text != "" {
		// Create a single segment if no segments but we have text
		f.counter++
		output := fmt.Sprintf("%d\n00:00:00,000 --> 00:00:30,000\n%s\n\n",
			f.counter, result.Text)
		return []byte(output), nil
	}

	var output string
	for _, seg := range result.Segments {
		f.counter++
		output += fmt.Sprintf("%d\n%s --> %s\n%s\n\n",
			f.counter,
			formatSRTTime(seg.Start),
			formatSRTTime(seg.End),
			seg.Text,
		)
	}

	return []byte(output), nil
}

// VTTFormatter outputs WebVTT subtitle format.
type VTTFormatter struct {
	headerWritten bool
}

func (f *VTTFormatter) Format(result *whisper.Result) ([]byte, error) {
	var output string

	if !f.headerWritten {
		output = "WEBVTT\n\n"
		f.headerWritten = true
	}

	if len(result.Segments) == 0 && result.Text != "" {
		output += fmt.Sprintf("00:00:00.000 --> 00:00:30.000\n%s\n\n", result.Text)
		return []byte(output), nil
	}

	for _, seg := range result.Segments {
		output += fmt.Sprintf("%s --> %s\n%s\n\n",
			formatVTTTime(seg.Start),
			formatVTTTime(seg.End),
			seg.Text,
		)
	}

	return []byte(output), nil
}

func formatSRTTime(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	ms := int(d.Milliseconds()) % 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}

func formatVTTTime(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	ms := int(d.Milliseconds()) % 1000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}
