package audio

import (
	"strings"
	"sync"
)

// StreamingBuffer implements whisper.cpp's streaming approach for low-latency
// transcription. Instead of waiting for full chunks, it transcribes every
// step_ms milliseconds using a sliding window of window_ms audio.
type StreamingBuffer struct {
	ring       *RingBuffer
	sampleRate int
	windowSize int // Window size in samples (e.g., 10s * 16000)
	stepSize   int // Step size in samples (e.g., 3s * 16000)
	mu         sync.Mutex
	accumulated int // Samples since last emission
}

// NewStreamingBuffer creates a buffer for streaming transcription.
// windowMs: size of audio window for each transcription (e.g., 10000ms)
// stepMs: transcribe every N milliseconds (e.g., 3000ms)
func NewStreamingBuffer(windowMs, stepMs, sampleRate int) *StreamingBuffer {
	windowSize := (windowMs * sampleRate) / 1000
	stepSize := (stepMs * sampleRate) / 1000

	return &StreamingBuffer{
		ring:       NewRingBuffer(windowSize),
		sampleRate: sampleRate,
		windowSize: windowSize,
		stepSize:   stepSize,
	}
}

// Write adds samples and returns the audio window when step size is reached.
// Returns nil if not enough samples accumulated yet.
func (s *StreamingBuffer) Write(samples []float32) []float32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.ring.Write(samples)
	s.accumulated += len(samples)

	if s.accumulated >= s.stepSize {
		s.accumulated = 0
		// Return the last windowSize samples (or all if less available)
		return s.ring.Read(s.windowSize)
	}
	return nil
}

// Flush returns any remaining audio as a final window.
func (s *StreamingBuffer) Flush() []float32 {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ring.Size() == 0 {
		return nil
	}

	result := s.ring.ReadAll()
	s.ring.Clear()
	s.accumulated = 0
	return result
}

// Clear resets the streaming buffer.
func (s *StreamingBuffer) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ring.Clear()
	s.accumulated = 0
}

// StreamingTranscriber wraps a transcriber with text diffing for incremental output.
// It tracks the previous transcription and emits only new text.
type StreamingTranscriber struct {
	lastText string
	mu       sync.Mutex
}

// NewStreamingTranscriber creates a new streaming transcriber.
func NewStreamingTranscriber() *StreamingTranscriber {
	return &StreamingTranscriber{}
}

// ExtractNewText compares new transcription to previous and returns only new content.
// Uses suffix matching to find what text is genuinely new.
func (s *StreamingTranscriber) ExtractNewText(fullText string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	fullText = strings.TrimSpace(fullText)
	if fullText == "" {
		return ""
	}

	newText := findNewSuffix(s.lastText, fullText)
	s.lastText = fullText

	return strings.TrimSpace(newText)
}

// Reset clears the transcription history.
func (s *StreamingTranscriber) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastText = ""
}

// findNewSuffix finds text in 'current' that is new compared to 'previous'.
// It looks for where 'current' diverges from 'previous' and returns the suffix.
func findNewSuffix(previous, current string) string {
	if previous == "" {
		return current
	}
	if current == "" {
		return ""
	}

	// Normalize for comparison
	prevWords := tokenize(previous)
	currWords := tokenize(current)

	if len(prevWords) == 0 {
		return current
	}
	if len(currWords) == 0 {
		return ""
	}

	// Find the longest suffix of prevWords that matches a prefix of currWords
	// This handles the sliding window overlap
	matchLen := findOverlap(prevWords, currWords)

	if matchLen >= len(currWords) {
		// No new content
		return ""
	}

	// Return words after the overlap
	newWords := currWords[matchLen:]
	return strings.Join(newWords, " ")
}

// tokenize splits text into words for comparison.
func tokenize(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Fields(text)
}

// findOverlap finds how many words from the end of 'prev' match
// the beginning of 'curr'. Returns the number of matching words.
func findOverlap(prev, curr []string) int {
	maxOverlap := len(prev)
	if maxOverlap > len(curr) {
		maxOverlap = len(curr)
	}

	// Try progressively smaller overlaps
	for overlapLen := maxOverlap; overlapLen > 0; overlapLen-- {
		// Check if last 'overlapLen' words of prev match first 'overlapLen' of curr
		prevSuffix := prev[len(prev)-overlapLen:]
		currPrefix := curr[:overlapLen]

		if wordsEqual(prevSuffix, currPrefix) {
			return overlapLen
		}
	}

	return 0
}

// wordsEqual compares two word slices case-insensitively.
func wordsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !strings.EqualFold(a[i], b[i]) {
			return false
		}
	}
	return true
}
