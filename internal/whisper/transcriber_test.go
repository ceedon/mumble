package whisper

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ceedon/mumble/internal/config"
)

// Integration tests (require model file)

func getModelPath() string {
	// Check common locations
	paths := []string{
		os.ExpandEnv("$HOME/.local/share/mumble/models/ggml-small.bin"),
		os.ExpandEnv("$HOME/.local/share/mumble/models/ggml-base.bin"),
		os.ExpandEnv("$HOME/.local/share/mumble/models/ggml-tiny.bin"),
	}

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func TestWhisperTranscriber_LoadReal(t *testing.T) {
	modelPath := getModelPath()
	if modelPath == "" {
		t.Skip("no whisper model found, skipping integration test")
	}

	cfg := &config.WhisperConfig{
		Threads:   4,
		ModelSize: "tiny",
		ModelPath: modelPath,
	}
	tr := NewTranscriberFromConfig(cfg)

	if err := tr.Load(modelPath); err != nil {
		if err == ErrWhisperNotAvailable {
			t.Skip("whisper.cpp not available, skipping integration test")
		}
		t.Fatalf("failed to load model: %v", err)
	}
	defer tr.Close()

	if !tr.IsLoaded() {
		t.Error("transcriber should be loaded")
	}
}

func TestWhisperTranscriber_TranscribeSilence(t *testing.T) {
	modelPath := getModelPath()
	if modelPath == "" {
		t.Skip("no whisper model found, skipping integration test")
	}

	cfg := &config.WhisperConfig{
		Threads:   4,
		ModelSize: "tiny",
		ModelPath: modelPath,
		Language:  "en",
	}
	tr := NewTranscriberFromConfig(cfg)

	if err := tr.Load(modelPath); err != nil {
		if err == ErrWhisperNotAvailable {
			t.Skip("whisper.cpp not available, skipping integration test")
		}
		t.Fatalf("failed to load model: %v", err)
	}
	defer tr.Close()

	// 1 second of silence
	samples := make([]float32, 16000)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := tr.Transcribe(ctx, samples)
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}

	// Silence should produce empty or minimal text
	t.Logf("Transcription of silence: '%s'", result.Text)
}

func TestWhisperTranscriber_TranscribeSineWave(t *testing.T) {
	modelPath := getModelPath()
	if modelPath == "" {
		t.Skip("no whisper model found, skipping integration test")
	}

	cfg := &config.WhisperConfig{
		Threads:   4,
		ModelSize: "tiny",
		ModelPath: modelPath,
		Language:  "en",
	}
	tr := NewTranscriberFromConfig(cfg)

	if err := tr.Load(modelPath); err != nil {
		if err == ErrWhisperNotAvailable {
			t.Skip("whisper.cpp not available, skipping integration test")
		}
		t.Fatalf("failed to load model: %v", err)
	}
	defer tr.Close()

	// Generate 2 seconds of 440Hz sine wave
	sampleRate := 16000
	duration := 2.0
	numSamples := int(float64(sampleRate) * duration)
	samples := make([]float32, numSamples)

	for i := range samples {
		t := float64(i) / float64(sampleRate)
		samples[i] = float32(0.5 * sin(2*3.14159*440*t))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := tr.Transcribe(ctx, samples)
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}

	// Sine wave should produce some output (might be music-related or noise)
	t.Logf("Transcription of sine wave: '%s'", result.Text)
}

// Helper for sine wave generation (avoid importing math)
func sin(x float64) float64 {
	// Taylor series approximation
	x = x - float64(int(x/(2*3.14159)))*2*3.14159
	if x > 3.14159 {
		x -= 2 * 3.14159
	}
	result := x
	term := x
	for i := 1; i < 10; i++ {
		term *= -x * x / float64((2*i)*(2*i+1))
		result += term
	}
	return result
}
