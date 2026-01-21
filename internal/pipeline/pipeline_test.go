package pipeline

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ceedon/mumble/internal/audio"
	"github.com/ceedon/mumble/internal/whisper"
)

// mockCapturer is a test double for audio.Capturer
type mockCapturer struct {
	mu           sync.Mutex
	device       string
	format       audio.Format
	opened       bool
	started      bool
	samples      [][]float32
	openErr      error
	startErr     error
	closeErr     error
}

func (m *mockCapturer) Open(device string, format audio.Format) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.openErr != nil {
		return m.openErr
	}
	m.device = device
	m.format = format
	m.opened = true
	return nil
}

func (m *mockCapturer) Start(ctx context.Context, ch chan<- []float32) error {
	m.mu.Lock()
	m.started = true
	samples := m.samples
	startErr := m.startErr
	m.mu.Unlock()

	if startErr != nil {
		return startErr
	}

	for _, s := range samples {
		select {
		case ch <- s:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	<-ctx.Done()
	return audio.ErrCaptureStopped
}

func (m *mockCapturer) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = false
	return nil
}

func (m *mockCapturer) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.opened = false
	return m.closeErr
}

func (m *mockCapturer) Device() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.device
}

func (m *mockCapturer) Format() audio.Format {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.format
}

// mockTranscriber is a test double for whisper.Transcriber
type mockTranscriber struct {
	mu          sync.Mutex
	loaded      bool
	results     []*whisper.Result
	resultIndex int
	loadErr     error
	transcribeErr error
	closeErr    error
}

func (m *mockTranscriber) Load(modelPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.loadErr != nil {
		return m.loadErr
	}
	m.loaded = true
	return nil
}

func (m *mockTranscriber) Transcribe(ctx context.Context, samples []float32) (*whisper.Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.transcribeErr != nil {
		return nil, m.transcribeErr
	}

	if m.resultIndex < len(m.results) {
		result := m.results[m.resultIndex]
		m.resultIndex++
		return result, nil
	}

	return &whisper.Result{
		Text:        "",
		ProcessedAt: time.Now(),
	}, nil
}

func (m *mockTranscriber) TranscribeWithLanguage(ctx context.Context, samples []float32, language string) (*whisper.Result, error) {
	return m.Transcribe(ctx, samples)
}

func (m *mockTranscriber) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loaded = false
	return m.closeErr
}

func (m *mockTranscriber) IsLoaded() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.loaded
}

// mockBuffer is a test double for AudioBuffer
type mockBuffer struct {
	mu     sync.Mutex
	chunks [][]float32
	flushed bool
}

func (m *mockBuffer) Write(samples []float32) []float32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Return the samples as a chunk immediately
	return samples
}

func (m *mockBuffer) Flush() []float32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.flushed = true
	return nil
}

func (m *mockBuffer) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chunks = nil
}

func TestPipeline_New(t *testing.T) {
	p := New(nil)
	if p == nil {
		t.Fatal("New returned nil")
	}
	if p.metrics == nil {
		t.Error("Metrics should be initialized")
	}
}

func TestPipeline_SetResultHandler(t *testing.T) {
	p := New(nil)

	called := false
	p.SetResultHandler(func(r *whisper.Result) {
		called = true
	})

	p.mu.Lock()
	handler := p.handler
	p.mu.Unlock()

	if handler == nil {
		t.Error("Handler should be set")
	}

	handler(&whisper.Result{})
	if !called {
		t.Error("Handler should have been called")
	}
}

func TestPipeline_StartStop(t *testing.T) {
	p := New(nil)

	// Set up mocks
	capturer := &mockCapturer{
		samples: [][]float32{{0.1, 0.2, 0.3}},
	}
	transcriber := &mockTranscriber{
		loaded: true,
		results: []*whisper.Result{
			{Text: "hello world", ProcessedAt: time.Now()},
		},
	}
	buffer := &mockBuffer{}

	p.capturer = capturer
	p.transcriber = transcriber
	p.audioBuffer = buffer

	ctx := context.Background()

	// Start should work
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Starting again should fail
	if err := p.Start(ctx); err != ErrAlreadyStarted {
		t.Errorf("Expected ErrAlreadyStarted, got: %v", err)
	}

	// Stop should work
	if err := p.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	// Stopping again should fail
	if err := p.Stop(); err != ErrNotStarted {
		t.Errorf("Expected ErrNotStarted, got: %v", err)
	}
}

func TestPipeline_ResultHandler_Called(t *testing.T) {
	p := New(nil)

	// Set up mocks
	capturer := &mockCapturer{
		samples: [][]float32{{0.1, 0.2, 0.3}},
	}
	transcriber := &mockTranscriber{
		loaded: true,
		results: []*whisper.Result{
			{Text: "hello world", ProcessedAt: time.Now()},
		},
	}
	buffer := &mockBuffer{}

	p.capturer = capturer
	p.transcriber = transcriber
	p.audioBuffer = buffer

	// Set up result handler
	var received *whisper.Result
	var receivedMu sync.Mutex
	done := make(chan struct{})

	p.SetResultHandler(func(r *whisper.Result) {
		receivedMu.Lock()
		received = r
		receivedMu.Unlock()
		close(done)
	})

	ctx := context.Background()
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Wait for result or timeout
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for result handler")
	}

	p.Stop()

	receivedMu.Lock()
	defer receivedMu.Unlock()

	if received == nil {
		t.Fatal("Result handler was not called")
	}
	if received.Text != "hello world" {
		t.Errorf("Expected 'hello world', got %q", received.Text)
	}
}

func TestPipeline_FiltersEmptyResults(t *testing.T) {
	p := New(nil)

	// Set up mocks with empty and non-empty results
	capturer := &mockCapturer{
		samples: [][]float32{
			{0.1, 0.2},
			{0.3, 0.4},
			{0.5, 0.6},
		},
	}
	transcriber := &mockTranscriber{
		loaded: true,
		results: []*whisper.Result{
			{Text: "", ProcessedAt: time.Now()},          // Should be filtered
			{Text: "hello", ProcessedAt: time.Now()},     // Should pass
			{Text: "[BLANK_AUDIO]", ProcessedAt: time.Now()}, // Should be filtered (placeholder)
		},
	}
	buffer := &mockBuffer{}

	p.capturer = capturer
	p.transcriber = transcriber
	p.audioBuffer = buffer

	var results []*whisper.Result
	var mu sync.Mutex
	done := make(chan struct{})

	p.SetResultHandler(func(r *whisper.Result) {
		mu.Lock()
		results = append(results, r)
		mu.Unlock()
		// Signal after first valid result
		select {
		case <-done:
		default:
			close(done)
		}
	})

	ctx := context.Background()
	if err := p.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Wait for results
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for results")
	}

	// Give time for potential additional results
	time.Sleep(50 * time.Millisecond)
	p.Stop()

	mu.Lock()
	defer mu.Unlock()

	if len(results) != 1 {
		t.Errorf("Expected 1 result (empty and placeholder filtered), got %d", len(results))
	}
	if len(results) > 0 && results[0].Text != "hello" {
		t.Errorf("Expected 'hello', got %q", results[0].Text)
	}
}

func TestPipeline_Close(t *testing.T) {
	p := New(nil)

	capturer := &mockCapturer{}
	transcriber := &mockTranscriber{loaded: true}

	p.capturer = capturer
	p.transcriber = transcriber

	if err := p.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	capturer.mu.Lock()
	capturerClosed := !capturer.opened
	capturer.mu.Unlock()

	transcriber.mu.Lock()
	transcriberClosed := !transcriber.loaded
	transcriber.mu.Unlock()

	if !capturerClosed {
		t.Error("Capturer should be closed")
	}
	if !transcriberClosed {
		t.Error("Transcriber should be closed")
	}
}

func TestPipeline_Close_WithErrors(t *testing.T) {
	p := New(nil)

	capturer := &mockCapturer{
		closeErr: context.DeadlineExceeded,
	}
	transcriber := &mockTranscriber{
		loaded:   true,
		closeErr: context.Canceled,
	}

	p.capturer = capturer
	p.transcriber = transcriber

	err := p.Close()
	if err == nil {
		t.Error("Close should return error when components fail to close")
	}
}
