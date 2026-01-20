package audio

import (
	"sync"
)

// RingBuffer is a thread-safe circular buffer for audio samples.
// It maintains a sliding window of audio data for Whisper processing,
// which requires 30-second chunks with 5-second overlap.
type RingBuffer struct {
	mu       sync.Mutex
	data     []float32
	capacity int
	writePos int
	size     int
}

// NewRingBuffer creates a new ring buffer with the specified capacity in samples.
// For 35 seconds at 16kHz: capacity = 35 * 16000 = 560000 samples
func NewRingBuffer(capacity int) *RingBuffer {
	return &RingBuffer{
		data:     make([]float32, capacity),
		capacity: capacity,
	}
}

// NewRingBufferDuration creates a ring buffer for the specified duration in seconds.
func NewRingBufferDuration(seconds int, sampleRate int) *RingBuffer {
	return NewRingBuffer(seconds * sampleRate)
}

// Write adds samples to the buffer, overwriting oldest data if full.
func (b *RingBuffer) Write(samples []float32) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, s := range samples {
		b.data[b.writePos] = s
		b.writePos = (b.writePos + 1) % b.capacity
		if b.size < b.capacity {
			b.size++
		}
	}
}

// Read returns the last n samples from the buffer.
// Returns fewer samples if buffer doesn't contain enough data.
func (b *RingBuffer) Read(n int) []float32 {
	b.mu.Lock()
	defer b.mu.Unlock()

	if n > b.size {
		n = b.size
	}

	result := make([]float32, n)

	// Calculate start position
	startPos := (b.writePos - n + b.capacity) % b.capacity

	for i := 0; i < n; i++ {
		result[i] = b.data[(startPos+i)%b.capacity]
	}

	return result
}

// ReadAll returns all samples currently in the buffer.
func (b *RingBuffer) ReadAll() []float32 {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.readLocked(b.size)
}

func (b *RingBuffer) readLocked(n int) []float32 {
	if n > b.size {
		n = b.size
	}

	result := make([]float32, n)
	startPos := (b.writePos - n + b.capacity) % b.capacity

	for i := 0; i < n; i++ {
		result[i] = b.data[(startPos+i)%b.capacity]
	}

	return result
}

// Size returns the current number of samples in the buffer.
func (b *RingBuffer) Size() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.size
}

// Capacity returns the maximum number of samples the buffer can hold.
func (b *RingBuffer) Capacity() int {
	return b.capacity
}

// Clear empties the buffer.
func (b *RingBuffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.size = 0
	b.writePos = 0
}

// IsFull returns true if the buffer is at capacity.
func (b *RingBuffer) IsFull() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.size == b.capacity
}

// Duration returns the duration of audio in the buffer in seconds.
func (b *RingBuffer) Duration(sampleRate int) float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return float64(b.size) / float64(sampleRate)
}

// ChunkBuffer manages audio chunks for Whisper processing.
// It accumulates audio and emits chunks of the specified size with overlap.
type ChunkBuffer struct {
	ring       *RingBuffer
	chunkSize  int // samples per chunk (e.g., 30s * 16000 = 480000)
	overlap    int // overlap samples (e.g., 5s * 16000 = 80000)
	sampleRate int
	mu         sync.Mutex
	lastChunk  int // samples since last chunk was emitted
}

// NewChunkBuffer creates a buffer that emits chunks for Whisper.
// chunkDuration: length of each chunk in seconds (typically 30)
// overlapDuration: overlap between chunks in seconds (typically 5)
func NewChunkBuffer(chunkDuration, overlapDuration, sampleRate int) *ChunkBuffer {
	chunkSize := chunkDuration * sampleRate
	overlap := overlapDuration * sampleRate
	// Buffer needs to hold chunk + overlap
	bufferSize := chunkSize + overlap

	return &ChunkBuffer{
		ring:       NewRingBuffer(bufferSize),
		chunkSize:  chunkSize,
		overlap:    overlap,
		sampleRate: sampleRate,
	}
}

// Write adds samples and returns a chunk if enough data is accumulated.
// Returns nil if not enough data for a chunk yet.
func (c *ChunkBuffer) Write(samples []float32) []float32 {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ring.Write(samples)
	c.lastChunk += len(samples)

	// Emit a chunk when we have enough new samples (chunk - overlap)
	threshold := c.chunkSize - c.overlap
	if c.lastChunk >= threshold && c.ring.Size() >= c.chunkSize {
		c.lastChunk = 0
		return c.ring.Read(c.chunkSize)
	}

	return nil
}

// Flush returns any remaining audio as a final chunk.
// Call this when stopping capture to process remaining audio.
func (c *ChunkBuffer) Flush() []float32 {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.ring.Size() == 0 {
		return nil
	}

	result := c.ring.ReadAll()
	c.ring.Clear()
	c.lastChunk = 0
	return result
}

// Clear resets the chunk buffer.
func (c *ChunkBuffer) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ring.Clear()
	c.lastChunk = 0
}
