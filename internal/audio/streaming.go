package audio

import (
	"strings"
	"sync"

	"github.com/lithammer/fuzzysearch/fuzzy"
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
// Uses character-level longest common substring to find overlap, handling
// Whisper's variable transcription without hardcoded word mappings.
func findNewSuffix(previous, current string) string {
	if previous == "" {
		return current
	}
	if current == "" {
		return ""
	}

	// Normalize for comparison (lowercase, minimal punctuation)
	prevNorm := normalize(previous)
	currNorm := normalize(current)

	if prevNorm == currNorm {
		return ""
	}

	// Find where the end of prev appears in curr using longest common substring
	// We want to find the longest suffix of prev that appears in curr
	overlapEnd := findLongestSuffixMatch(prevNorm, currNorm)

	if overlapEnd >= len(currNorm) {
		return "" // No new content
	}

	// Return the new portion after the overlap
	newText := strings.TrimSpace(currNorm[overlapEnd:])
	return newText
}

// normalize prepares text for comparison: lowercase, collapse whitespace, remove most punctuation.
func normalize(text string) string {
	text = strings.ToLower(text)

	var result strings.Builder
	lastWasSpace := true // Start true to trim leading space

	for _, r := range text {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if isAlphaNum {
			result.WriteRune(r)
			lastWasSpace = false
		} else if !lastWasSpace {
			result.WriteRune(' ')
			lastWasSpace = true
		}
	}

	return strings.TrimSpace(result.String())
}

// findLongestSuffixMatch finds the position in curr after the longest matching suffix of prev.
// Returns the character position in curr where new content begins.
func findLongestSuffixMatch(prev, curr string) int {
	if len(prev) == 0 || len(curr) == 0 {
		return 0
	}

	// Try progressively shorter suffixes of prev
	// Start from a reasonable suffix length (don't try the entire prev)
	maxSuffixLen := min(len(prev), len(curr))

	for suffixLen := maxSuffixLen; suffixLen >= 3; suffixLen-- {
		suffix := prev[len(prev)-suffixLen:]

		// Find this suffix in curr
		idx := strings.Index(curr, suffix)
		if idx != -1 {
			return idx + suffixLen
		}
	}

	// No substantial suffix found, try word-level matching as fallback
	return findWordLevelOverlap(prev, curr)
}

// findWordLevelOverlap finds overlap using word boundaries when character matching fails.
func findWordLevelOverlap(prev, curr string) int {
	prevWords := strings.Fields(prev)
	currWords := strings.Fields(curr)

	if len(prevWords) == 0 || len(currWords) == 0 {
		return 0
	}

	// Try to find the last few words of prev at the start of curr
	maxWords := min(len(prevWords), len(currWords), 5)

	for numWords := maxWords; numWords >= 1; numWords-- {
		// Get last numWords from prev
		prevSuffix := prevWords[len(prevWords)-numWords:]

		// Check if currWords starts with these words (with fuzzy matching)
		if wordsMatchFuzzy(prevSuffix, currWords[:numWords]) {
			// Found match, return position after these words
			matchedText := strings.Join(currWords[:numWords], " ")
			idx := strings.Index(curr, matchedText)
			if idx != -1 {
				return idx + len(matchedText)
			}
			// Fallback: just skip numWords worth
			pos := 0
			for i := 0; i < numWords && i < len(currWords); i++ {
				pos = strings.Index(curr[pos:], currWords[i])
				if pos == -1 {
					return 0
				}
				pos += len(currWords[i])
			}
			return pos
		}
	}

	return 0
}

// wordsMatchFuzzy checks if two word slices match, allowing edit distance of 1 per word.
func wordsMatchFuzzy(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] && fuzzy.LevenshteinDistance(a[i], b[i]) > 1 {
			return false
		}
	}
	return true
}
