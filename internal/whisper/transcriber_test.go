package whisper

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.Language != "auto" {
		t.Errorf("expected language 'auto', got %s", opts.Language)
	}
	if opts.Threads != 4 {
		t.Errorf("expected 4 threads, got %d", opts.Threads)
	}
	if opts.Translate {
		t.Error("expected translate to be false")
	}
}

func TestNewTranscriber(t *testing.T) {
	opts := DefaultOptions()
	tr := NewTranscriber(opts)

	if tr == nil {
		t.Fatal("expected non-nil transcriber")
	}

	if tr.IsLoaded() {
		t.Error("new transcriber should not be loaded")
	}
}

func TestWhisperTranscriber_LoadNotFound(t *testing.T) {
	tr := NewTranscriber(DefaultOptions())

	err := tr.Load("/nonexistent/model.bin")
	if err == nil {
		t.Error("expected error for non-existent model")
	}
	// Skip detailed error check when whisper.cpp stub is in use
	if err == ErrWhisperNotAvailable {
		t.Skip("whisper.cpp not available, skipping detailed test")
	}
}

func TestWhisperTranscriber_TranscribeNotLoaded(t *testing.T) {
	tr := NewTranscriber(DefaultOptions())

	_, err := tr.Transcribe(context.Background(), []float32{0.0})
	// When whisper.cpp stub is in use, we get ErrWhisperNotAvailable instead
	if err == ErrWhisperNotAvailable {
		t.Skip("whisper.cpp not available, skipping detailed test")
	}
	if err != ErrNotInitialized {
		t.Errorf("expected ErrNotInitialized, got %v", err)
	}
}

func TestWhisperTranscriber_CloseNotLoaded(t *testing.T) {
	tr := NewTranscriber(DefaultOptions())

	err := tr.Close()
	if err != nil {
		t.Errorf("close on unloaded transcriber should not error: %v", err)
	}
}

// MockTranscriber tests

func TestMockTranscriber_Basic(t *testing.T) {
	responses := []string{"hello", "world"}
	mock := NewMockTranscriber(responses)

	if mock.IsLoaded() {
		t.Error("mock should not be loaded before Load()")
	}

	if err := mock.Load("any/path"); err != nil {
		t.Errorf("mock Load should not fail: %v", err)
	}

	if !mock.IsLoaded() {
		t.Error("mock should be loaded after Load()")
	}
}

func TestMockTranscriber_Transcribe(t *testing.T) {
	responses := []string{"hello", "world", "test"}
	mock := NewMockTranscriber(responses)
	mock.ProcessDelay = 0 // Disable delay for faster tests
	mock.Load("test")

	ctx := context.Background()
	samples := make([]float32, 16000) // 1 second of audio

	// First transcription
	result, err := mock.Transcribe(ctx, samples)
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}
	if result.Text != "hello" {
		t.Errorf("expected 'hello', got '%s'", result.Text)
	}

	// Second transcription
	result, err = mock.Transcribe(ctx, samples)
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}
	if result.Text != "world" {
		t.Errorf("expected 'world', got '%s'", result.Text)
	}

	// Third transcription
	result, err = mock.Transcribe(ctx, samples)
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}
	if result.Text != "test" {
		t.Errorf("expected 'test', got '%s'", result.Text)
	}

	// Fourth transcription should cycle back
	result, err = mock.Transcribe(ctx, samples)
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}
	if result.Text != "hello" {
		t.Errorf("expected 'hello' (cycle), got '%s'", result.Text)
	}
}

func TestMockTranscriber_TranscribeNotLoaded(t *testing.T) {
	mock := NewMockTranscriber([]string{"test"})

	_, err := mock.Transcribe(context.Background(), []float32{0.0})
	if err != ErrNotInitialized {
		t.Errorf("expected ErrNotInitialized, got %v", err)
	}
}

func TestMockTranscriber_TranscribeWithLanguage(t *testing.T) {
	mock := NewMockTranscriber([]string{"bonjour"})
	mock.ProcessDelay = 0
	mock.Load("test")

	result, err := mock.TranscribeWithLanguage(context.Background(), make([]float32, 16000), "fr")
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}
	if result.Language != "fr" {
		t.Errorf("expected language 'fr', got '%s'", result.Language)
	}
}

func TestMockTranscriber_ContextCancellation(t *testing.T) {
	mock := NewMockTranscriber([]string{"test"})
	mock.ProcessDelay = 1 * time.Second
	mock.Load("test")

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := mock.Transcribe(ctx, make([]float32, 16000))
	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestMockTranscriber_EmptyResponses(t *testing.T) {
	mock := NewMockTranscriber([]string{})
	mock.ProcessDelay = 0
	mock.Load("test")

	result, err := mock.Transcribe(context.Background(), make([]float32, 16000))
	if err != nil {
		t.Fatalf("transcribe failed: %v", err)
	}
	if result.Text != "" {
		t.Errorf("expected empty text, got '%s'", result.Text)
	}
}

func TestMockTranscriber_Close(t *testing.T) {
	mock := NewMockTranscriber([]string{"test"})
	mock.Load("test")

	if err := mock.Close(); err != nil {
		t.Errorf("close failed: %v", err)
	}

	if mock.IsLoaded() {
		t.Error("mock should not be loaded after Close()")
	}
}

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

	tr := NewTranscriber(DefaultOptions())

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

	if tr.ModelPath() != modelPath {
		t.Errorf("expected model path %s, got %s", modelPath, tr.ModelPath())
	}
}

func TestWhisperTranscriber_TranscribeSilence(t *testing.T) {
	modelPath := getModelPath()
	if modelPath == "" {
		t.Skip("no whisper model found, skipping integration test")
	}

	tr := NewTranscriber(Options{
		Language: "en",
		Threads:  4,
	})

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

	tr := NewTranscriber(Options{
		Language: "en",
		Threads:  4,
	})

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

// Model validation tests

func TestValidateModel_NotFound(t *testing.T) {
	err := ValidateModel("/nonexistent/model.bin")
	if err == nil {
		t.Error("expected error for non-existent model")
	}
}

func TestValidateModel_TooSmall(t *testing.T) {
	// Create a temporary small file
	tmpDir := t.TempDir()
	smallFile := filepath.Join(tmpDir, "small.bin")
	if err := os.WriteFile(smallFile, []byte("too small"), 0644); err != nil {
		t.Fatal(err)
	}

	err := ValidateModel(smallFile)
	if err == nil {
		t.Error("expected error for small file")
	}
}

func TestGetModelInfo(t *testing.T) {
	info, err := GetModelInfo("/nonexistent/ggml-small.bin")
	if err != nil {
		t.Fatalf("GetModelInfo failed: %v", err)
	}

	if info.Exists {
		t.Error("non-existent file should not exist")
	}
	if info.Size != ModelSmall {
		t.Errorf("expected size 'small', got '%s'", info.Size)
	}
}

func TestModelDownloadURL(t *testing.T) {
	url := ModelDownloadURL(ModelBase)
	expected := "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"
	if url != expected {
		t.Errorf("expected %s, got %s", expected, url)
	}
}

func TestDefaultModelPath(t *testing.T) {
	path := DefaultModelPath(ModelSmall)
	if !filepath.IsAbs(path) {
		// Path might use ~ which isn't absolute, that's ok
		if path[0] != '~' && !filepath.IsAbs(path) {
			t.Errorf("expected absolute path or ~ path, got %s", path)
		}
	}
	if !contains(path, "ggml-small.bin") {
		t.Errorf("expected path to contain 'ggml-small.bin', got %s", path)
	}
}
