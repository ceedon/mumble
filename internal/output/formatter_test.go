package output

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ceedon/mumble/internal/whisper"
)

func TestNewFormatter_Text(t *testing.T) {
	f := NewFormatter(FormatText, false)

	if _, ok := f.(*TextFormatter); !ok {
		t.Error("Expected TextFormatter for FormatText")
	}
}

func TestNewFormatter_JSON(t *testing.T) {
	f := NewFormatter(FormatJSON, false)

	if _, ok := f.(*JSONFormatter); !ok {
		t.Error("Expected JSONFormatter for FormatJSON")
	}
}

func TestNewFormatter_Default(t *testing.T) {
	f := NewFormatter(Format("unknown"), false)

	if _, ok := f.(*TextFormatter); !ok {
		t.Error("Expected TextFormatter as default for unknown format")
	}
}

func TestTextFormatter_Format_Basic(t *testing.T) {
	f := &TextFormatter{IncludeTimestamps: false}

	result := &whisper.Result{
		Text:        "hello world",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	expected := "hello world\n"
	if string(data) != expected {
		t.Errorf("Expected %q, got %q", expected, string(data))
	}
}

func TestTextFormatter_Format_WithTimestamps(t *testing.T) {
	f := &TextFormatter{IncludeTimestamps: true}

	processedAt := time.Date(2024, 6, 15, 14, 30, 45, 0, time.UTC)
	result := &whisper.Result{
		Text:        "hello world",
		ProcessedAt: processedAt,
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	expected := "[2024-06-15 14:30:45] hello world\n"
	if string(data) != expected {
		t.Errorf("Expected %q, got %q", expected, string(data))
	}
}

func TestTextFormatter_Format_EmptyText(t *testing.T) {
	f := &TextFormatter{IncludeTimestamps: false}

	result := &whisper.Result{
		Text:        "",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if data != nil {
		t.Errorf("Expected nil for empty text, got %q", string(data))
	}
}

func TestTextFormatter_Format_Multiline(t *testing.T) {
	f := &TextFormatter{IncludeTimestamps: false}

	result := &whisper.Result{
		Text:        "line one\nline two",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	expected := "line one\nline two\n"
	if string(data) != expected {
		t.Errorf("Expected %q, got %q", expected, string(data))
	}
}

func TestJSONFormatter_Format_Basic(t *testing.T) {
	f := &JSONFormatter{}

	processedAt := time.Date(2024, 6, 15, 14, 30, 45, 0, time.UTC)
	result := &whisper.Result{
		Text:        "hello world",
		Language:    "en",
		Duration:    5 * time.Second,
		ProcessedAt: processedAt,
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	// Should be valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}

	// Check key fields
	if parsed["text"] != "hello world" {
		t.Errorf("text mismatch: got %v", parsed["text"])
	}
	if parsed["language"] != "en" {
		t.Errorf("language mismatch: got %v", parsed["language"])
	}
}

func TestJSONFormatter_Format_EmptyText(t *testing.T) {
	f := &JSONFormatter{}

	result := &whisper.Result{
		Text:        "",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if data != nil {
		t.Errorf("Expected nil for empty text, got %q", string(data))
	}
}

func TestJSONFormatter_Format_EndsWithNewline(t *testing.T) {
	f := &JSONFormatter{}

	result := &whisper.Result{
		Text:        "test",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	if !strings.HasSuffix(string(data), "\n") {
		t.Error("JSON output should end with newline")
	}
}

func TestJSONFormatter_Format_WithSegments(t *testing.T) {
	f := &JSONFormatter{}

	result := &whisper.Result{
		Text:        "hello world",
		ProcessedAt: time.Now(),
		Segments: []whisper.Segment{
			{
				Text:       "hello",
				Start:      0,
				End:        500 * time.Millisecond,
				Confidence: 0.95,
			},
			{
				Text:       "world",
				Start:      500 * time.Millisecond,
				End:        1 * time.Second,
				Confidence: 0.92,
			},
		},
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	// Verify segments are in output
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}

	segments, ok := parsed["segments"].([]interface{})
	if !ok {
		t.Fatal("segments should be an array")
	}
	if len(segments) != 2 {
		t.Errorf("Expected 2 segments, got %d", len(segments))
	}
}

func TestTextFormatter_Format_SpecialCharacters(t *testing.T) {
	f := &TextFormatter{IncludeTimestamps: false}

	result := &whisper.Result{
		Text:        "hello \"world\" <test> & stuff",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	// Text format should preserve special characters as-is
	expected := "hello \"world\" <test> & stuff\n"
	if string(data) != expected {
		t.Errorf("Expected %q, got %q", expected, string(data))
	}
}

func TestJSONFormatter_Format_SpecialCharacters(t *testing.T) {
	f := &JSONFormatter{}

	result := &whisper.Result{
		Text:        "hello \"world\" test",
		ProcessedAt: time.Now(),
	}

	data, err := f.Format(result)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}

	// Should properly escape JSON special characters (quotes)
	if !strings.Contains(string(data), `"text":"hello \"world\" test"`) {
		t.Errorf("Special characters not properly escaped: %s", data)
	}

	// Verify it can be parsed back
	var parsed whisper.Result
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}
	if parsed.Text != "hello \"world\" test" {
		t.Errorf("Round-trip mismatch: got %q", parsed.Text)
	}
}
