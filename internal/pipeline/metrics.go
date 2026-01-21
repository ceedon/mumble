package pipeline

import (
	"sync"
	"time"
)

// Metrics tracks pipeline performance metrics.
type Metrics struct {
	mu sync.RWMutex

	// Counters
	chunksProcessed int64
	bytesProcessed  int64
	errorsCount     int64

	// Latency tracking (rolling window)
	latencies     []time.Duration
	latencyWindow int
	latencyIndex  int

	// Timestamps
	startTime     time.Time
	lastChunkTime time.Time
}

// NewMetrics creates a new metrics tracker.
func NewMetrics() *Metrics {
	return &Metrics{
		latencyWindow: 100, // Keep last 100 measurements
		latencies:     make([]time.Duration, 100),
		startTime:     time.Now(),
	}
}

// RecordChunk records a processed audio chunk.
func (m *Metrics) RecordChunk(bytes int64, latency time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.chunksProcessed++
	m.bytesProcessed += bytes
	m.lastChunkTime = time.Now()

	// Record latency in rolling window
	m.latencies[m.latencyIndex] = latency
	m.latencyIndex = (m.latencyIndex + 1) % m.latencyWindow
}

// RecordError records an error.
func (m *Metrics) RecordError() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorsCount++
}
