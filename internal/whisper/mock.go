package whisper

import (
	"context"
	"sync"
	"time"
)

// MockTranscriber is a test implementation that returns canned responses.
type MockTranscriber struct {
	mu           sync.Mutex
	loaded       bool
	responses    []string
	index        int
	ProcessDelay time.Duration // Simulated processing time
}

// NewMockTranscriber creates a mock transcriber for testing.
func NewMockTranscriber(responses []string) *MockTranscriber {
	return &MockTranscriber{
		responses:    responses,
		ProcessDelay: 100 * time.Millisecond,
	}
}

func (m *MockTranscriber) Load(modelPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loaded = true
	return nil
}

func (m *MockTranscriber) Transcribe(ctx context.Context, samples []float32) (*Result, error) {
	return m.TranscribeWithLanguage(ctx, samples, "en")
}

func (m *MockTranscriber) TranscribeWithLanguage(ctx context.Context, samples []float32, language string) (*Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.loaded {
		return nil, ErrNotInitialized
	}

	// Simulate processing time
	if m.ProcessDelay > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(m.ProcessDelay):
		}
	}

	if len(m.responses) == 0 {
		return NewResult("", nil, language), nil
	}

	text := m.responses[m.index%len(m.responses)]
	m.index++

	// Create a segment for the mock response
	duration := time.Duration(len(samples)) * time.Second / 16000
	segments := []Segment{
		{
			Text:  text,
			Start: 0,
			End:   duration,
		},
	}

	return NewResult(text, segments, language), nil
}

func (m *MockTranscriber) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loaded = false
	return nil
}

func (m *MockTranscriber) IsLoaded() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loaded
}
