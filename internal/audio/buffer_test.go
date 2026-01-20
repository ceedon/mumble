package audio

import (
	"testing"
)

func TestRingBuffer_WriteRead(t *testing.T) {
	buf := NewRingBuffer(10)

	// Write some samples
	buf.Write([]float32{1, 2, 3, 4, 5})

	if buf.Size() != 5 {
		t.Errorf("expected size 5, got %d", buf.Size())
	}

	// Read them back
	samples := buf.Read(5)
	if len(samples) != 5 {
		t.Errorf("expected 5 samples, got %d", len(samples))
	}

	expected := []float32{1, 2, 3, 4, 5}
	for i, s := range samples {
		if s != expected[i] {
			t.Errorf("sample %d: expected %f, got %f", i, expected[i], s)
		}
	}
}

func TestRingBuffer_ReadPartial(t *testing.T) {
	buf := NewRingBuffer(10)
	buf.Write([]float32{1, 2, 3, 4, 5})

	// Read only 3 samples (most recent)
	samples := buf.Read(3)
	if len(samples) != 3 {
		t.Errorf("expected 3 samples, got %d", len(samples))
	}

	expected := []float32{3, 4, 5}
	for i, s := range samples {
		if s != expected[i] {
			t.Errorf("sample %d: expected %f, got %f", i, expected[i], s)
		}
	}
}

func TestRingBuffer_ReadMoreThanAvailable(t *testing.T) {
	buf := NewRingBuffer(10)
	buf.Write([]float32{1, 2, 3})

	// Try to read more than available
	samples := buf.Read(10)
	if len(samples) != 3 {
		t.Errorf("expected 3 samples (all available), got %d", len(samples))
	}
}

func TestRingBuffer_Overflow(t *testing.T) {
	buf := NewRingBuffer(5)

	// Write more than capacity
	buf.Write([]float32{1, 2, 3, 4, 5, 6, 7})

	if buf.Size() != 5 {
		t.Errorf("expected size 5 (capacity), got %d", buf.Size())
	}

	// Should contain the most recent 5 samples
	samples := buf.Read(5)
	expected := []float32{3, 4, 5, 6, 7}
	for i, s := range samples {
		if s != expected[i] {
			t.Errorf("sample %d: expected %f, got %f", i, expected[i], s)
		}
	}
}

func TestRingBuffer_IsFull(t *testing.T) {
	buf := NewRingBuffer(3)

	if buf.IsFull() {
		t.Error("empty buffer should not be full")
	}

	buf.Write([]float32{1, 2})
	if buf.IsFull() {
		t.Error("partially filled buffer should not be full")
	}

	buf.Write([]float32{3})
	if !buf.IsFull() {
		t.Error("buffer at capacity should be full")
	}
}

func TestRingBuffer_Clear(t *testing.T) {
	buf := NewRingBuffer(10)
	buf.Write([]float32{1, 2, 3, 4, 5})

	buf.Clear()

	if buf.Size() != 0 {
		t.Errorf("expected size 0 after clear, got %d", buf.Size())
	}

	samples := buf.ReadAll()
	if len(samples) != 0 {
		t.Errorf("expected empty slice after clear, got %d samples", len(samples))
	}
}

func TestRingBuffer_Duration(t *testing.T) {
	buf := NewRingBuffer(16000 * 5) // 5 seconds at 16kHz

	// Write 2 seconds of audio
	samples := make([]float32, 16000*2)
	buf.Write(samples)

	duration := buf.Duration(16000)
	if duration != 2.0 {
		t.Errorf("expected duration 2.0, got %f", duration)
	}
}

func TestRingBuffer_ReadAll(t *testing.T) {
	buf := NewRingBuffer(10)
	buf.Write([]float32{1, 2, 3, 4, 5})

	samples := buf.ReadAll()
	if len(samples) != 5 {
		t.Errorf("expected 5 samples, got %d", len(samples))
	}

	expected := []float32{1, 2, 3, 4, 5}
	for i, s := range samples {
		if s != expected[i] {
			t.Errorf("sample %d: expected %f, got %f", i, expected[i], s)
		}
	}
}

func TestRingBufferDuration_Creation(t *testing.T) {
	buf := NewRingBufferDuration(30, 16000)

	expectedCapacity := 30 * 16000
	if buf.Capacity() != expectedCapacity {
		t.Errorf("expected capacity %d, got %d", expectedCapacity, buf.Capacity())
	}
}

func TestChunkBuffer_WriteNoChunk(t *testing.T) {
	// 5 second chunks, 1 second overlap
	cb := NewChunkBuffer(5, 1, 16000)

	// Write 2 seconds of audio - not enough for a chunk
	samples := make([]float32, 16000*2)
	chunk := cb.Write(samples)

	if chunk != nil {
		t.Error("expected no chunk with insufficient data")
	}
}

func TestChunkBuffer_WriteWithChunk(t *testing.T) {
	// 5 second chunks, 1 second overlap
	// Need (5-1) = 4 seconds of new data to emit a chunk
	cb := NewChunkBuffer(5, 1, 16000)

	// Write enough data for the buffer first (need 5 seconds total)
	samples := make([]float32, 16000*5)
	for i := range samples {
		samples[i] = float32(i)
	}
	chunk := cb.Write(samples)

	// With 5 seconds written and threshold of 4 seconds, we should get a chunk
	if chunk == nil {
		t.Error("expected chunk after writing 5 seconds")
	}

	if len(chunk) != 16000*5 {
		t.Errorf("expected chunk of %d samples, got %d", 16000*5, len(chunk))
	}
}

func TestChunkBuffer_ChunkOverlap(t *testing.T) {
	// 3 second chunks, 1 second overlap
	cb := NewChunkBuffer(3, 1, 100) // 100 samples/sec for easier testing

	// First fill: 3 seconds (300 samples)
	samples1 := make([]float32, 300)
	for i := range samples1 {
		samples1[i] = float32(i)
	}
	chunk1 := cb.Write(samples1)

	if chunk1 == nil {
		t.Fatal("expected first chunk")
	}

	// Write another 2 seconds (200 samples) - threshold is 3-1=2 seconds
	samples2 := make([]float32, 200)
	for i := range samples2 {
		samples2[i] = float32(300 + i) // Continue sequence
	}
	chunk2 := cb.Write(samples2)

	if chunk2 == nil {
		t.Fatal("expected second chunk")
	}

	// The overlap should mean chunk2 starts with samples from the end of chunk1
	// chunk2 should contain samples from position 200-500 (300 samples)
	// First sample of chunk2 should be 200.0
	if chunk2[0] != 200.0 {
		t.Errorf("expected first sample of second chunk to be 200.0 (overlap), got %f", chunk2[0])
	}
}

func TestChunkBuffer_Flush(t *testing.T) {
	cb := NewChunkBuffer(5, 1, 16000)

	// Write less than a full chunk
	samples := make([]float32, 16000*2)
	for i := range samples {
		samples[i] = float32(i)
	}
	cb.Write(samples)

	// Flush should return all buffered data
	flushed := cb.Flush()

	if flushed == nil {
		t.Error("expected flushed data")
	}

	if len(flushed) != 16000*2 {
		t.Errorf("expected %d flushed samples, got %d", 16000*2, len(flushed))
	}

	// After flush, buffer should be empty
	flushed2 := cb.Flush()
	if flushed2 != nil {
		t.Error("expected nil from second flush")
	}
}

func TestChunkBuffer_Clear(t *testing.T) {
	cb := NewChunkBuffer(5, 1, 16000)

	samples := make([]float32, 16000*2)
	cb.Write(samples)

	cb.Clear()

	flushed := cb.Flush()
	if flushed != nil {
		t.Error("expected nil after clear")
	}
}

func TestRingBuffer_WrapAround(t *testing.T) {
	buf := NewRingBuffer(5)

	// Write and wrap around multiple times
	for i := 0; i < 3; i++ {
		buf.Write([]float32{float32(i*10 + 1), float32(i*10 + 2), float32(i*10 + 3)})
	}

	// Should contain the last 5 samples: 13, 21, 22, 23
	// Actually after 3 writes of 3 samples each = 9 samples
	// Into buffer of 5, we keep last 5: 13, 21, 22, 23
	// Wait - let me recalculate:
	// Write 1: [1, 2, 3, _, _] size=3
	// Write 2: [1, 2, 3, 11, 12] -> wrap [13, 2, 3, 11, 12] size=5
	// Write 3: [13, 21, 22, 23, 12] -> actually [21, 22, 23, 11, 12] size=5
	// Hmm, let me trace through more carefully
	// After write 1 (1,2,3): data=[1,2,3,0,0], writePos=3, size=3
	// After write 2 (11,12,13): data=[1,2,3,11,12], writePos=5%5=0, then continue
	//   actually: 11->pos3, 12->pos4, 13->pos0 (wrap), data=[13,2,3,11,12], writePos=1, size=5
	// After write 3 (21,22,23): 21->pos1, 22->pos2, 23->pos3, data=[13,21,22,23,12], writePos=4, size=5
	// Read 5: startPos = (4 - 5 + 5) % 5 = 4, so we read from pos 4,0,1,2,3 = [12,13,21,22,23]

	samples := buf.Read(5)
	expected := []float32{12, 13, 21, 22, 23}
	for i, s := range samples {
		if s != expected[i] {
			t.Errorf("sample %d: expected %f, got %f", i, expected[i], s)
		}
	}
}
