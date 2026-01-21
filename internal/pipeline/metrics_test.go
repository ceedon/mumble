package pipeline

import (
	"testing"
	"time"
)

func TestNewMetrics(t *testing.T) {
	m := NewMetrics()

	if m == nil {
		t.Fatal("NewMetrics returned nil")
	}

	if m.latencyWindow != 100 {
		t.Errorf("Expected latency window of 100, got %d", m.latencyWindow)
	}

	if len(m.latencies) != 100 {
		t.Errorf("Expected latencies slice of length 100, got %d", len(m.latencies))
	}

	if m.startTime.IsZero() {
		t.Error("Start time should be set")
	}
}

func TestMetrics_RecordChunk(t *testing.T) {
	m := NewMetrics()

	// Record a chunk
	m.RecordChunk(1024, 50*time.Millisecond)

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.chunksProcessed != 1 {
		t.Errorf("Expected 1 chunk processed, got %d", m.chunksProcessed)
	}

	if m.bytesProcessed != 1024 {
		t.Errorf("Expected 1024 bytes processed, got %d", m.bytesProcessed)
	}

	if m.latencies[0] != 50*time.Millisecond {
		t.Errorf("Expected latency of 50ms, got %v", m.latencies[0])
	}

	if m.lastChunkTime.IsZero() {
		t.Error("Last chunk time should be set")
	}
}

func TestMetrics_RecordChunk_Multiple(t *testing.T) {
	m := NewMetrics()

	// Record multiple chunks
	for i := 0; i < 5; i++ {
		m.RecordChunk(int64(100*(i+1)), time.Duration(i+1)*10*time.Millisecond)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.chunksProcessed != 5 {
		t.Errorf("Expected 5 chunks processed, got %d", m.chunksProcessed)
	}

	// 100 + 200 + 300 + 400 + 500 = 1500
	if m.bytesProcessed != 1500 {
		t.Errorf("Expected 1500 bytes processed, got %d", m.bytesProcessed)
	}

	// Check latencies are recorded
	for i := 0; i < 5; i++ {
		expected := time.Duration(i+1) * 10 * time.Millisecond
		if m.latencies[i] != expected {
			t.Errorf("Latency[%d]: expected %v, got %v", i, expected, m.latencies[i])
		}
	}
}

func TestMetrics_RecordChunk_RollingWindow(t *testing.T) {
	m := NewMetrics()

	// Record more chunks than the window size
	for i := 0; i < 105; i++ {
		m.RecordChunk(100, time.Duration(i)*time.Millisecond)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.chunksProcessed != 105 {
		t.Errorf("Expected 105 chunks processed, got %d", m.chunksProcessed)
	}

	// Index should have wrapped around
	if m.latencyIndex != 5 {
		t.Errorf("Expected latency index of 5 after wrap, got %d", m.latencyIndex)
	}

	// The values at positions 0-4 should be the most recent (100-104ms)
	for i := 0; i < 5; i++ {
		expected := time.Duration(100+i) * time.Millisecond
		if m.latencies[i] != expected {
			t.Errorf("Latency[%d]: expected %v, got %v", i, expected, m.latencies[i])
		}
	}
}

func TestMetrics_RecordError(t *testing.T) {
	m := NewMetrics()

	m.RecordError()
	m.RecordError()
	m.RecordError()

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.errorsCount != 3 {
		t.Errorf("Expected 3 errors, got %d", m.errorsCount)
	}
}

func TestMetrics_Concurrent(t *testing.T) {
	m := NewMetrics()

	done := make(chan struct{})

	// Start multiple goroutines recording chunks
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				m.RecordChunk(100, time.Millisecond)
			}
			done <- struct{}{}
		}()
	}

	// Start goroutines recording errors
	for i := 0; i < 5; i++ {
		go func() {
			for j := 0; j < 50; j++ {
				m.RecordError()
			}
			done <- struct{}{}
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 15; i++ {
		<-done
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.chunksProcessed != 1000 {
		t.Errorf("Expected 1000 chunks processed, got %d", m.chunksProcessed)
	}

	if m.errorsCount != 250 {
		t.Errorf("Expected 250 errors, got %d", m.errorsCount)
	}
}
