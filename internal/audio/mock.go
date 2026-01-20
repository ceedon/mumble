package audio

import (
	"context"
	"encoding/binary"
	"io"
	"math"
	"os"
	"sync"
	"time"
)

// MockCapturer implements the Capturer interface for testing.
// It can generate sine waves, play back samples from a slice, or read from a WAV file.
type MockCapturer struct {
	mu      sync.Mutex
	device  string
	format  Format
	running bool
	stopCh  chan struct{}

	// Sample source configuration
	source     MockSource
	samples    []float32 // Pre-loaded samples
	sampleRate int       // Rate at which to emit samples

	// Statistics
	totalSamplesEmitted int
}

// MockSource determines where the MockCapturer gets its audio data.
type MockSource int

const (
	// MockSourceSineWave generates a 440Hz sine wave
	MockSourceSineWave MockSource = iota
	// MockSourceSilence generates silence (zeros)
	MockSourceSilence
	// MockSourceSamples uses pre-loaded samples (set via SetSamples)
	MockSourceSamples
)

// NewMockCapturer creates a new mock capturer for testing.
func NewMockCapturer() *MockCapturer {
	return &MockCapturer{
		source:     MockSourceSineWave,
		sampleRate: WhisperSampleRate,
	}
}

// SetSource sets the audio source type.
func (m *MockCapturer) SetSource(source MockSource) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.source = source
}

// SetSamples sets pre-loaded samples for MockSourceSamples mode.
func (m *MockCapturer) SetSamples(samples []float32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.samples = samples
	m.source = MockSourceSamples
}

// LoadWAV loads samples from a WAV file.
// The file must be 16-bit PCM, mono, at the expected sample rate.
func (m *MockCapturer) LoadWAV(path string) error {
	samples, err := loadWAVFile(path)
	if err != nil {
		return err
	}
	m.SetSamples(samples)
	return nil
}

// TotalSamplesEmitted returns the total number of samples emitted during capture.
func (m *MockCapturer) TotalSamplesEmitted() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.totalSamplesEmitted
}

// Open initializes the mock capturer.
func (m *MockCapturer) Open(device string, format Format) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return ErrDeviceBusy
	}

	m.device = device
	m.format = format
	m.stopCh = make(chan struct{})
	m.totalSamplesEmitted = 0

	return nil
}

// Start begins emitting audio samples.
func (m *MockCapturer) Start(ctx context.Context, samples chan<- []float32) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return ErrDeviceBusy
	}
	m.running = true
	source := m.source
	preloadedSamples := m.samples
	sampleRate := m.sampleRate
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		m.running = false
		m.mu.Unlock()
	}()

	// Emit samples at realistic rate
	chunkSize := sampleRate / 10 // 100ms chunks
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	sampleIndex := 0 // For pre-loaded samples

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-m.stopCh:
			return ErrCaptureStopped
		case <-ticker.C:
			var chunk []float32

			switch source {
			case MockSourceSineWave:
				chunk = m.generateSineWave(chunkSize, sampleIndex)
			case MockSourceSilence:
				chunk = make([]float32, chunkSize)
			case MockSourceSamples:
				chunk, sampleIndex = m.getPreloadedChunk(preloadedSamples, sampleIndex, chunkSize)
				if chunk == nil {
					// End of samples
					return nil
				}
			}

			sampleIndex += len(chunk)

			m.mu.Lock()
			m.totalSamplesEmitted += len(chunk)
			m.mu.Unlock()

			select {
			case samples <- chunk:
			case <-ctx.Done():
				return ctx.Err()
			case <-m.stopCh:
				return ErrCaptureStopped
			}
		}
	}
}

// generateSineWave generates a chunk of sine wave samples.
func (m *MockCapturer) generateSineWave(chunkSize, startIndex int) []float32 {
	chunk := make([]float32, chunkSize)
	frequency := 440.0 // Hz

	m.mu.Lock()
	sampleRate := m.sampleRate
	m.mu.Unlock()

	for i := range chunk {
		t := float64(startIndex+i) / float64(sampleRate)
		chunk[i] = float32(math.Sin(2 * math.Pi * frequency * t))
	}
	return chunk
}

// getPreloadedChunk returns a chunk from pre-loaded samples.
func (m *MockCapturer) getPreloadedChunk(samples []float32, startIndex, chunkSize int) ([]float32, int) {
	if startIndex >= len(samples) {
		return nil, startIndex
	}

	end := startIndex + chunkSize
	if end > len(samples) {
		end = len(samples)
	}

	chunk := make([]float32, end-startIndex)
	copy(chunk, samples[startIndex:end])

	return chunk, startIndex
}

// Stop stops the mock capturer.
func (m *MockCapturer) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return nil
	}

	select {
	case <-m.stopCh:
	default:
		close(m.stopCh)
	}

	return nil
}

// Close releases resources.
func (m *MockCapturer) Close() error {
	return m.Stop()
}

// Device returns the device name.
func (m *MockCapturer) Device() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.device
}

// Format returns the audio format.
func (m *MockCapturer) Format() Format {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.format
}

// loadWAVFile loads a WAV file and returns float32 samples.
func loadWAVFile(path string) ([]float32, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Read WAV header
	header := make([]byte, 44)
	if _, err := io.ReadFull(f, header); err != nil {
		return nil, err
	}

	// Verify RIFF header
	if string(header[0:4]) != "RIFF" || string(header[8:12]) != "WAVE" {
		return nil, ErrUnsupportedFormat
	}

	// Get audio format info
	numChannels := int(binary.LittleEndian.Uint16(header[22:24]))
	bitsPerSample := int(binary.LittleEndian.Uint16(header[34:36]))

	if numChannels != 1 || bitsPerSample != 16 {
		return nil, ErrUnsupportedFormat
	}

	// Read data chunk size
	dataSize := int(binary.LittleEndian.Uint32(header[40:44]))

	// Read audio data
	data := make([]byte, dataSize)
	if _, err := io.ReadFull(f, data); err != nil {
		return nil, err
	}

	// Convert to float32
	return int16BytesToFloat32(data), nil
}

// GenerateSineWaveSamples generates a sine wave for testing.
// Returns samples at the given frequency for the specified duration.
func GenerateSineWaveSamples(frequency float64, duration time.Duration, sampleRate int) []float32 {
	numSamples := int(duration.Seconds() * float64(sampleRate))
	samples := make([]float32, numSamples)

	for i := range samples {
		t := float64(i) / float64(sampleRate)
		samples[i] = float32(math.Sin(2 * math.Pi * frequency * t))
	}

	return samples
}

// GenerateNoiseSamples generates white noise for testing.
func GenerateNoiseSamples(duration time.Duration, sampleRate int) []float32 {
	numSamples := int(duration.Seconds() * float64(sampleRate))
	samples := make([]float32, numSamples)

	// Simple linear congruential generator for reproducibility
	seed := uint32(42)
	for i := range samples {
		seed = seed*1103515245 + 12345
		// Convert to [-1, 1] range
		samples[i] = float32(seed)/float32(math.MaxUint32)*2 - 1
	}

	return samples
}
