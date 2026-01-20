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

// ChunksProcessed returns the total number of chunks processed.
func (m *Metrics) ChunksProcessed() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.chunksProcessed
}

// BytesProcessed returns the total bytes processed.
func (m *Metrics) BytesProcessed() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.bytesProcessed
}

// ErrorsCount returns the total error count.
func (m *Metrics) ErrorsCount() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.errorsCount
}

// AverageLatency returns the average latency over the rolling window.
func (m *Metrics) AverageLatency() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.chunksProcessed == 0 {
		return 0
	}

	count := m.chunksProcessed
	if count > int64(m.latencyWindow) {
		count = int64(m.latencyWindow)
	}

	var total time.Duration
	for i := int64(0); i < count; i++ {
		total += m.latencies[i]
	}

	return total / time.Duration(count)
}

// Uptime returns how long the pipeline has been running.
func (m *Metrics) Uptime() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return time.Since(m.startTime)
}

// LastChunkAge returns time since the last chunk was processed.
func (m *Metrics) LastChunkAge() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.lastChunkTime.IsZero() {
		return m.Uptime()
	}
	return time.Since(m.lastChunkTime)
}

// Snapshot returns a copy of current metrics.
type MetricsSnapshot struct {
	ChunksProcessed int64
	BytesProcessed  int64
	ErrorsCount     int64
	AverageLatency  time.Duration
	Uptime          time.Duration
	LastChunkAge    time.Duration
}

func (m *Metrics) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		ChunksProcessed: m.ChunksProcessed(),
		BytesProcessed:  m.BytesProcessed(),
		ErrorsCount:     m.ErrorsCount(),
		AverageLatency:  m.AverageLatency(),
		Uptime:          m.Uptime(),
		LastChunkAge:    m.LastChunkAge(),
	}
}

// Reset clears all metrics.
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.chunksProcessed = 0
	m.bytesProcessed = 0
	m.errorsCount = 0
	m.latencyIndex = 0
	m.latencies = make([]time.Duration, m.latencyWindow)
	m.startTime = time.Now()
	m.lastChunkTime = time.Time{}
}
