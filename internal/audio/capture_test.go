package audio

import (
	"math"
	"testing"
)

func TestFloat32ToInt16Bytes(t *testing.T) {
	tests := []struct {
		name     string
		input    []float32
		expected []byte
	}{
		{
			name:     "zero",
			input:    []float32{0.0},
			expected: []byte{0, 0},
		},
		{
			name:     "max positive",
			input:    []float32{1.0},
			expected: []byte{0xFF, 0x7F}, // 32767 in little-endian
		},
		{
			name:     "max negative",
			input:    []float32{-1.0},
			expected: []byte{0x01, 0x80}, // -32767 in little-endian
		},
		{
			name:     "half positive",
			input:    []float32{0.5},
			expected: []byte{0xFF, 0x3F}, // ~16383 in little-endian
		},
		{
			name:     "multiple samples",
			input:    []float32{0.0, 1.0, -1.0},
			expected: []byte{0, 0, 0xFF, 0x7F, 0x01, 0x80},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := float32ToInt16Bytes(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d bytes, got %d", len(tt.expected), len(result))
				return
			}
			for i, b := range result {
				if b != tt.expected[i] {
					t.Errorf("byte %d: expected 0x%02X, got 0x%02X", i, tt.expected[i], b)
				}
			}
		})
	}
}

func TestFloat32ToInt16Bytes_Clamping(t *testing.T) {
	// Values beyond [-1.0, 1.0] should be clamped
	overMax := []float32{2.0}
	result := float32ToInt16Bytes(overMax)
	// Should be clamped to max (32767)
	if result[0] != 0xFF || result[1] != 0x7F {
		t.Errorf("expected clamped to max, got 0x%02X%02X", result[1], result[0])
	}

	underMin := []float32{-2.0}
	result = float32ToInt16Bytes(underMin)
	// Should be clamped to min (-32767)
	if result[0] != 0x01 || result[1] != 0x80 {
		t.Errorf("expected clamped to min, got 0x%02X%02X", result[1], result[0])
	}
}

func TestInt16BytesToFloat32(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []float32
	}{
		{
			name:     "zero",
			input:    []byte{0, 0},
			expected: []float32{0.0},
		},
		{
			name:     "max positive",
			input:    []byte{0xFF, 0x7F}, // 32767
			expected: []float32{1.0},
		},
		{
			name:     "max negative",
			input:    []byte{0x01, 0x80}, // -32767
			expected: []float32{-1.0},
		},
		{
			name:     "multiple samples",
			input:    []byte{0, 0, 0xFF, 0x7F, 0x01, 0x80},
			expected: []float32{0.0, 1.0, -1.0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := int16BytesToFloat32(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d samples, got %d", len(tt.expected), len(result))
				return
			}
			for i, s := range result {
				diff := math.Abs(float64(s - tt.expected[i]))
				if diff > 0.0001 {
					t.Errorf("sample %d: expected %f, got %f", i, tt.expected[i], s)
				}
			}
		})
	}
}

func TestInt16BytesToFloat32_OddBytes(t *testing.T) {
	// Odd number of bytes - last byte should be ignored
	input := []byte{0, 0, 0xFF}
	result := int16BytesToFloat32(input)
	if len(result) != 1 {
		t.Errorf("expected 1 sample from 3 bytes, got %d", len(result))
	}
}

func TestRoundTripConversion(t *testing.T) {
	// Test that converting float32 -> int16 bytes -> float32 preserves values
	// within the precision of int16
	originals := []float32{0.0, 0.5, -0.5, 0.25, -0.25, 0.9, -0.9}

	for _, orig := range originals {
		bytes := float32ToInt16Bytes([]float32{orig})
		back := int16BytesToFloat32(bytes)

		// int16 has ~15 bits of precision, so expect ~1/32767 error
		maxError := 1.0 / 32767.0
		diff := math.Abs(float64(orig - back[0]))

		if diff > maxError*2 { // Allow 2x for rounding
			t.Errorf("round trip error for %f: got %f (diff %f)", orig, back[0], diff)
		}
	}
}

func TestRoundTripConversion_LargeBuffer(t *testing.T) {
	// Test with a realistic audio buffer
	sampleRate := 16000
	duration := 0.1 // 100ms
	numSamples := int(float64(sampleRate) * duration)

	// Generate a sine wave
	original := make([]float32, numSamples)
	for i := range original {
		// 440Hz sine wave
		original[i] = float32(math.Sin(2 * math.Pi * 440 * float64(i) / float64(sampleRate)))
	}

	bytes := float32ToInt16Bytes(original)
	back := int16BytesToFloat32(bytes)

	if len(back) != len(original) {
		t.Errorf("expected %d samples, got %d", len(original), len(back))
		return
	}

	// Calculate RMS error
	var sumSquaredError float64
	for i := range original {
		diff := float64(original[i] - back[i])
		sumSquaredError += diff * diff
	}
	rmsError := math.Sqrt(sumSquaredError / float64(len(original)))

	// int16 quantization error should be small
	maxRMSError := 1.0 / 32767.0 * 2
	if rmsError > maxRMSError {
		t.Errorf("RMS error too high: %f (max %f)", rmsError, maxRMSError)
	}
}

func TestDefaultFormat(t *testing.T) {
	f := DefaultFormat()

	if f.SampleRate != WhisperSampleRate {
		t.Errorf("expected sample rate %d, got %d", WhisperSampleRate, f.SampleRate)
	}
	if f.Channels != 1 {
		t.Errorf("expected 1 channel, got %d", f.Channels)
	}
	if f.BitDepth != 16 {
		t.Errorf("expected 16-bit depth, got %d", f.BitDepth)
	}
}

func TestNewCapturer(t *testing.T) {
	// Test PipeWire backend
	c, err := NewCapturer(BackendPipeWire)
	if err != nil {
		t.Errorf("unexpected error for PipeWire: %v", err)
	}
	if c == nil {
		t.Error("expected non-nil capturer")
	}

	// Test PulseAudio backend (should use PipeWire compat)
	c, err = NewCapturer(BackendPulseAudio)
	if err != nil {
		t.Errorf("unexpected error for PulseAudio: %v", err)
	}
	if c == nil {
		t.Error("expected non-nil capturer")
	}

	// Test ALSA backend (not implemented)
	_, err = NewCapturer(BackendALSA)
	if err == nil {
		t.Error("expected error for ALSA backend")
	}

	// Test unknown backend
	_, err = NewCapturer(Backend("unknown"))
	if err == nil {
		t.Error("expected error for unknown backend")
	}
}

func BenchmarkFloat32ToInt16Bytes(b *testing.B) {
	// Simulate 100ms of audio at 16kHz
	samples := make([]float32, 1600)
	for i := range samples {
		samples[i] = float32(i%200-100) / 100.0
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		float32ToInt16Bytes(samples)
	}
}

func BenchmarkInt16BytesToFloat32(b *testing.B) {
	// Simulate 100ms of audio at 16kHz (3200 bytes)
	bytes := make([]byte, 3200)
	for i := range bytes {
		bytes[i] = byte(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		int16BytesToFloat32(bytes)
	}
}
