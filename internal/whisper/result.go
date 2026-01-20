package whisper

import (
	"encoding/json"
	"fmt"
	"time"
)

// Segment represents a transcribed segment with timing information.
type Segment struct {
	Text       string        `json:"text"`
	Start      time.Duration `json:"start"`
	End        time.Duration `json:"end"`
	Confidence float32       `json:"confidence"`
}

// Result represents the output of a transcription.
type Result struct {
	Text        string        `json:"text"`
	Segments    []Segment     `json:"segments"`
	Language    string        `json:"language"`
	Duration    time.Duration `json:"duration"`
	ProcessedAt time.Time     `json:"processed_at"`
}

// NewResult creates a new transcription result.
func NewResult(text string, segments []Segment, language string) *Result {
	var duration time.Duration
	if len(segments) > 0 {
		duration = segments[len(segments)-1].End
	}

	return &Result{
		Text:        text,
		Segments:    segments,
		Language:    language,
		Duration:    duration,
		ProcessedAt: time.Now(),
	}
}

// String returns the transcribed text.
func (r *Result) String() string {
	return r.Text
}

// JSON returns the result as JSON.
func (r *Result) JSON() ([]byte, error) {
	return json.Marshal(r)
}

// SRT returns the result in SRT subtitle format.
func (r *Result) SRT() string {
	var result string
	for i, seg := range r.Segments {
		result += fmt.Sprintf("%d\n", i+1)
		result += fmt.Sprintf("%s --> %s\n", formatSRTTime(seg.Start), formatSRTTime(seg.End))
		result += seg.Text + "\n\n"
	}
	return result
}

// VTT returns the result in WebVTT subtitle format.
func (r *Result) VTT() string {
	result := "WEBVTT\n\n"
	for _, seg := range r.Segments {
		result += fmt.Sprintf("%s --> %s\n", formatVTTTime(seg.Start), formatVTTTime(seg.End))
		result += seg.Text + "\n\n"
	}
	return result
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

// TimestampedLine returns a formatted line with timestamp for logging.
func (r *Result) TimestampedLine() string {
	ts := r.ProcessedAt.Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s] %s", ts, r.Text)
}

// IsPlaceholder returns true if the result is a whisper placeholder (not real speech).
// Whisper outputs placeholders like [BLANK_AUDIO], [MUSIC], [APPLAUSE], etc.
func (r *Result) IsPlaceholder() bool {
	text := r.Text
	if len(text) < 3 {
		return false
	}
	// Check if text is wrapped in brackets like [BLANK_AUDIO]
	if text[0] == '[' && text[len(text)-1] == ']' {
		return true
	}
	// Check if text is wrapped in parentheses like (music)
	if text[0] == '(' && text[len(text)-1] == ')' {
		return true
	}
	return false
}
