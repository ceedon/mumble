package audio

import (
	"math"
	"testing"
)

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
