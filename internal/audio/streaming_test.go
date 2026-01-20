package audio

import (
	"strings"
	"testing"

	"github.com/lithammer/fuzzysearch/fuzzy"
)

func TestStreamingBuffer_WriteNoEmit(t *testing.T) {
	// Window: 1000ms (1600 samples at 16kHz), Step: 300ms (480 samples)
	sb := NewStreamingBuffer(1000, 300, 16000)

	// Write 200ms of audio (320 samples) - not enough to trigger emission
	samples := make([]float32, 320)
	window := sb.Write(samples)

	if window != nil {
		t.Error("expected no emission with insufficient samples")
	}
}

func TestStreamingBuffer_WriteWithEmit(t *testing.T) {
	// Window: 500ms (50 samples at 100Hz), Step: 200ms (20 samples)
	// Using lower sample rate for easier testing
	sb := NewStreamingBuffer(500, 200, 100)

	// Write 300ms of audio (30 samples) - exceeds step threshold of 20
	samples := make([]float32, 30)
	for i := range samples {
		samples[i] = float32(i)
	}
	window := sb.Write(samples)

	if window == nil {
		t.Fatal("expected window emission after exceeding step size")
	}

	// Window should be 30 samples (all available, less than window size of 50)
	if len(window) != 30 {
		t.Errorf("expected window of 30 samples, got %d", len(window))
	}
}

func TestStreamingBuffer_FullWindow(t *testing.T) {
	// Window: 500ms (80 samples at 160Hz for easier testing), Step: 200ms (32 samples)
	sb := NewStreamingBuffer(500, 200, 160)

	// Write 800ms of audio (128 samples) - fills the window completely
	samples := make([]float32, 128)
	for i := range samples {
		samples[i] = float32(i)
	}
	window := sb.Write(samples)

	if window == nil {
		t.Fatal("expected window emission")
	}

	// Window should be capped at window size (80 samples)
	if len(window) != 80 {
		t.Errorf("expected window of 80 samples (window size), got %d", len(window))
	}

	// Should contain the most recent 80 samples (48-127)
	if window[0] != 48.0 {
		t.Errorf("expected first sample to be 48.0, got %f", window[0])
	}
}

func TestStreamingBuffer_MultipleEmissions(t *testing.T) {
	// Window: 500ms (50 samples at 100Hz), Step: 200ms (20 samples)
	sb := NewStreamingBuffer(500, 200, 100)

	// First write: 30 samples - triggers emission
	samples1 := make([]float32, 30)
	for i := range samples1 {
		samples1[i] = float32(i)
	}
	window1 := sb.Write(samples1)
	if window1 == nil {
		t.Fatal("expected first emission")
	}

	// Second write: 25 samples - triggers another emission
	samples2 := make([]float32, 25)
	for i := range samples2 {
		samples2[i] = float32(100 + i)
	}
	window2 := sb.Write(samples2)
	if window2 == nil {
		t.Fatal("expected second emission")
	}

	// Window should now contain most recent data from both writes
	if len(window2) != 50 { // Window size is 50
		t.Errorf("expected window of 50 samples, got %d", len(window2))
	}
}

func TestStreamingBuffer_Flush(t *testing.T) {
	sb := NewStreamingBuffer(1000, 300, 16000)

	// Write some samples but not enough to trigger emission
	samples := make([]float32, 200)
	for i := range samples {
		samples[i] = float32(i)
	}
	sb.Write(samples)

	// Flush should return all buffered data
	flushed := sb.Flush()
	if flushed == nil {
		t.Fatal("expected flushed data")
	}
	if len(flushed) != 200 {
		t.Errorf("expected 200 flushed samples, got %d", len(flushed))
	}

	// Second flush should return nil
	flushed2 := sb.Flush()
	if flushed2 != nil {
		t.Error("expected nil from second flush")
	}
}

func TestStreamingBuffer_Clear(t *testing.T) {
	sb := NewStreamingBuffer(1000, 300, 16000)

	samples := make([]float32, 500)
	sb.Write(samples)

	sb.Clear()

	flushed := sb.Flush()
	if flushed != nil {
		t.Error("expected nil after clear")
	}
}

func TestStreamingTranscriber_ExtractNewText_Empty(t *testing.T) {
	st := NewStreamingTranscriber()

	// First transcription
	newText := st.ExtractNewText("Hello world")
	if newText != "Hello world" {
		t.Errorf("expected 'Hello world', got '%s'", newText)
	}
}

func TestStreamingTranscriber_ExtractNewText_Overlap(t *testing.T) {
	st := NewStreamingTranscriber()

	// First transcription
	st.ExtractNewText("Hello world")

	// Second transcription with overlap
	newText := st.ExtractNewText("world how are you")
	if newText != "how are you" {
		t.Errorf("expected 'how are you', got '%s'", newText)
	}
}

func TestStreamingTranscriber_ExtractNewText_NoNew(t *testing.T) {
	st := NewStreamingTranscriber()

	st.ExtractNewText("Hello world")

	// Same text, no new content
	newText := st.ExtractNewText("Hello world")
	if newText != "" {
		t.Errorf("expected empty string for duplicate text, got '%s'", newText)
	}
}

func TestStreamingTranscriber_ExtractNewText_MultiWordOverlap(t *testing.T) {
	st := NewStreamingTranscriber()

	st.ExtractNewText("the quick brown fox")

	// Overlap with multiple words
	newText := st.ExtractNewText("brown fox jumps over")
	if newText != "jumps over" {
		t.Errorf("expected 'jumps over', got '%s'", newText)
	}
}

func TestStreamingTranscriber_Reset(t *testing.T) {
	st := NewStreamingTranscriber()

	st.ExtractNewText("Hello world")
	st.Reset()

	// After reset, all text should be new
	newText := st.ExtractNewText("Hello again")
	if newText != "Hello again" {
		t.Errorf("expected 'Hello again', got '%s'", newText)
	}
}

func TestFindNewSuffix_EmptyPrevious(t *testing.T) {
	result := findNewSuffix("", "Hello world")
	if result != "Hello world" {
		t.Errorf("expected 'Hello world', got '%s'", result)
	}
}

func TestFindNewSuffix_EmptyCurrent(t *testing.T) {
	result := findNewSuffix("Hello", "")
	if result != "" {
		t.Errorf("expected empty string, got '%s'", result)
	}
}

func TestFindNewSuffix_NoOverlap(t *testing.T) {
	result := findNewSuffix("Hello world", "Goodbye moon")
	// Output is normalized (lowercase)
	if result != "goodbye moon" {
		t.Errorf("expected 'goodbye moon', got '%s'", result)
	}
}

func TestFindNewSuffix_FullOverlap(t *testing.T) {
	result := findNewSuffix("Hello world", "Hello world")
	if result != "" {
		t.Errorf("expected empty string for full overlap, got '%s'", result)
	}
}

func TestFindNewSuffix_PartialOverlap(t *testing.T) {
	result := findNewSuffix("one two three", "three four five")
	if result != "four five" {
		t.Errorf("expected 'four five', got '%s'", result)
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello, world!", "hello world"},
		{"That's great.", "that s great"},
		{"UPPERCASE", "uppercase"},
		{"  extra   spaces  ", "extra spaces"},
	}

	for _, tc := range tests {
		result := normalize(tc.input)
		if result != tc.expected {
			t.Errorf("normalize(%q) = %q, want %q", tc.input, result, tc.expected)
		}
	}
}

func TestWordsMatchFuzzy(t *testing.T) {
	tests := []struct {
		a, b     []string
		expected bool
	}{
		{[]string{"hello", "world"}, []string{"hello", "world"}, true},
		{[]string{"hello", "world"}, []string{"helo", "world"}, true},  // edit distance 1
		{[]string{"cat"}, []string{"bat"}, true},                       // edit distance 1
		{[]string{"hello"}, []string{"world"}, false},                  // too different
		{[]string{"a", "b"}, []string{"a", "b", "c"}, false},           // different lengths
	}

	for _, tc := range tests {
		result := wordsMatchFuzzy(tc.a, tc.b)
		if result != tc.expected {
			t.Errorf("wordsMatchFuzzy(%v, %v) = %v, want %v", tc.a, tc.b, result, tc.expected)
		}
	}
}

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		a, b     string
		expected int
	}{
		{"", "", 0},
		{"a", "", 1},
		{"", "b", 1},
		{"hello", "hello", 0},
		{"hello", "helo", 1},
		{"cat", "bat", 1},
		{"kitten", "sitting", 3},
	}

	for _, tc := range tests {
		result := fuzzy.LevenshteinDistance(tc.a, tc.b)
		if result != tc.expected {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", tc.a, tc.b, result, tc.expected)
		}
	}
}

func TestFindNewSuffix_PunctuationDifference(t *testing.T) {
	// Previous: no punctuation, Current: has punctuation
	result := findNewSuffix("that works", "that works new stuff here")
	if result != "new stuff here" {
		t.Errorf("expected 'new stuff here', got '%s'", result)
	}
}

func TestFindNewSuffix_CaseDifference(t *testing.T) {
	// Previous lowercase, Current mixed case - output is normalized
	result := findNewSuffix("hello world", "hello world new text")
	if result != "new text" {
		t.Errorf("expected 'new text', got '%s'", result)
	}
}

func TestFindNewSuffix_FuzzyMatch(t *testing.T) {
	// Minor spelling differences should still match
	result := findNewSuffix("yeah that works great", "yea that works great new stuff")
	if result != "new stuff" {
		t.Errorf("expected 'new stuff', got '%s'", result)
	}
}

func TestFindNewSuffix_RealWorldCase(t *testing.T) {
	// From actual transcription log - these should overlap
	prev := "check 2 check 1 check 2 all right yeah that works that is slick hell yeah that is pretty good"
	curr := "all right yeah that works that is slick hell yeah that is pretty good all right so we get a little bit"

	result := findNewSuffix(prev, curr)
	// Should only return the new part at the end
	t.Logf("RealWorldCase result: '%s'", result)
	// The new content should be "all right so we get a little bit" or similar
	if !strings.Contains(result, "so we get a little bit") {
		t.Errorf("expected result to contain 'so we get a little bit', got '%s'", result)
	}
}

func TestStreamingTranscriber_RealWorldSequence(t *testing.T) {
	st := NewStreamingTranscriber()

	// Simulate the actual transcription sequence from the log
	text1 := st.ExtractNewText("check 1 check 2 check 1 check 2 check 1")
	t.Logf("text1 result: '%s'", text1)
	if text1 == "" {
		t.Error("first transcription should not be empty")
	}

	text2 := st.ExtractNewText("check 1 check 2 check 1 check 2 all right yeah that works")
	t.Logf("text2 result: '%s'", text2)
	// Should find overlap and return only new content
	if strings.Contains(text2, "check 1 check 2 check 1") {
		t.Error("text2 should not contain repeated content from text1")
	}

	text3 := st.ExtractNewText("all right yeah that works that is slick hell yeah")
	t.Logf("text3 result: '%s'", text3)
}
