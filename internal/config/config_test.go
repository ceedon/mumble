package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg == nil {
		t.Fatal("Default() returned nil")
	}
	if cfg.Whisper.ModelSize != DefaultModelSize {
		t.Errorf("expected model size %q, got %q", DefaultModelSize, cfg.Whisper.ModelSize)
	}
}

func TestResolve_ModelPathFromSize(t *testing.T) {
	tests := []struct {
		name        string
		modelSize   string
		wantContain string
	}{
		{"tiny", "tiny", "ggml-tiny.bin"},
		{"base", "base", "ggml-base.bin"},
		{"small", "small", "ggml-small.bin"},
		{"medium", "medium", "ggml-medium.bin"},
		{"large", "large", "ggml-large.bin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			cfg.Whisper.ModelSize = tt.modelSize
			cfg.Resolve()

			if !strings.Contains(cfg.Whisper.ModelPath, tt.wantContain) {
				t.Errorf("ModelPath = %q, want to contain %q", cfg.Whisper.ModelPath, tt.wantContain)
			}
		})
	}
}

func TestResolve_ExplicitPathNotOverridden(t *testing.T) {
	cfg := Default()
	cfg.Whisper.ModelSize = "tiny"
	cfg.Whisper.ModelPath = "/custom/path/model.bin"
	cfg.Resolve()

	if cfg.Whisper.ModelPath != "/custom/path/model.bin" {
		t.Errorf("explicit ModelPath was overridden: got %q", cfg.Whisper.ModelPath)
	}
}

func TestModelPathForSize(t *testing.T) {
	path := ModelPathForSize("tiny")
	if !strings.HasSuffix(path, "ggml-tiny.bin") {
		t.Errorf("ModelPathForSize(tiny) = %q, want suffix ggml-tiny.bin", path)
	}
	if !strings.Contains(path, "mumble") {
		t.Errorf("ModelPathForSize(tiny) = %q, want to contain 'mumble'", path)
	}
}

func TestValidModelSizes(t *testing.T) {
	expected := []string{"tiny", "base", "small", "medium", "large"}
	if len(ValidModelSizes) != len(expected) {
		t.Fatalf("ValidModelSizes has %d elements, want %d", len(ValidModelSizes), len(expected))
	}
	for i, size := range expected {
		if ValidModelSizes[i] != size {
			t.Errorf("ValidModelSizes[%d] = %q, want %q", i, ValidModelSizes[i], size)
		}
	}
}

func TestLoadOrDefault_NoFile(t *testing.T) {
	cfg, err := LoadOrDefault("/nonexistent/config.toml")
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}
	if cfg == nil {
		t.Fatal("LoadOrDefault returned nil config")
	}
	// Model path should be resolved
	if cfg.Whisper.ModelPath == "" {
		t.Error("ModelPath should be resolved from ModelSize")
	}
}

func TestLoad_WithModelSize(t *testing.T) {
	// Create a temp config file with model_size = "tiny"
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")
	content := `
[whisper]
model_size = "tiny"
threads = 4
language = "en"

[audio]
source = "pipewire"
sample_rate = 16000
channels = 1
buffer_size = 3072
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Model path should be resolved from model_size
	if !strings.Contains(cfg.Whisper.ModelPath, "ggml-tiny.bin") {
		t.Errorf("ModelPath = %q, want to contain ggml-tiny.bin", cfg.Whisper.ModelPath)
	}
}
