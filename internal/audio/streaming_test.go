package audio

import (
	"testing"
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
	if result != "Goodbye moon" {
		t.Errorf("expected 'Goodbye moon', got '%s'", result)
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

func TestTokenize_Empty(t *testing.T) {
	result := tokenize("")
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestTokenize_Whitespace(t *testing.T) {
	result := tokenize("   ")
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestTokenize_Normal(t *testing.T) {
	result := tokenize("hello world")
	if len(result) != 2 {
		t.Errorf("expected 2 words, got %d", len(result))
	}
	if result[0] != "hello" || result[1] != "world" {
		t.Errorf("expected [hello, world], got %v", result)
	}
}

func TestWordsEqual_CaseInsensitive(t *testing.T) {
	if !wordsEqual([]string{"Hello", "World"}, []string{"hello", "world"}) {
		t.Error("expected words to be equal case-insensitively")
	}
}

func TestWordsEqual_DifferentLength(t *testing.T) {
	if wordsEqual([]string{"a", "b"}, []string{"a"}) {
		t.Error("expected words of different lengths to not be equal")
	}
}

func TestFindOverlap_NoOverlap(t *testing.T) {
	overlap := findOverlap([]string{"a", "b"}, []string{"c", "d"})
	if overlap != 0 {
		t.Errorf("expected 0 overlap, got %d", overlap)
	}
}

func TestFindOverlap_FullOverlap(t *testing.T) {
	overlap := findOverlap([]string{"a", "b", "c"}, []string{"a", "b", "c"})
	if overlap != 3 {
		t.Errorf("expected 3 overlap, got %d", overlap)
	}
}

func TestFindOverlap_PartialOverlap(t *testing.T) {
	overlap := findOverlap([]string{"one", "two", "three"}, []string{"two", "three", "four"})
	if overlap != 2 {
		t.Errorf("expected 2 overlap, got %d", overlap)
	}
}
