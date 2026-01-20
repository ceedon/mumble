package whisper

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ceedon/mumble/internal/config"
)

// Model sizes and their approximate file sizes.
const (
	ModelTiny   = "tiny"   // ~75 MB
	ModelBase   = "base"   // ~142 MB
	ModelSmall  = "small"  // ~466 MB
	ModelMedium = "medium" // ~1.5 GB
	ModelLarge  = "large"  // ~2.9 GB
)

var (
	ErrModelNotFound = errors.New("model file not found")
	ErrInvalidModel  = errors.New("invalid model file")
)

// ModelInfo contains information about a Whisper model.
type ModelInfo struct {
	Size     string
	Path     string
	Exists   bool
	FileSize int64
}

// GetModelInfo returns information about a model file.
func GetModelInfo(path string) (*ModelInfo, error) {
	expandedPath := config.ExpandPath(path)

	info := &ModelInfo{
		Path: expandedPath,
	}

	// Extract size from filename (e.g., ggml-small.bin -> small)
	base := filepath.Base(expandedPath)
	for _, size := range []string{ModelTiny, ModelBase, ModelSmall, ModelMedium, ModelLarge} {
		if contains(base, size) {
			info.Size = size
			break
		}
	}

	stat, err := os.Stat(expandedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return info, nil
		}
		return nil, err
	}

	info.Exists = true
	info.FileSize = stat.Size()

	return info, nil
}

// ValidateModel checks if a model file exists and is valid.
func ValidateModel(path string) error {
	info, err := GetModelInfo(path)
	if err != nil {
		return err
	}

	if !info.Exists {
		return fmt.Errorf("%w: %s", ErrModelNotFound, info.Path)
	}

	// Basic validation: check minimum file size
	// Smallest model (tiny) is ~75MB
	minSize := int64(50 * 1024 * 1024) // 50 MB
	if info.FileSize < minSize {
		return fmt.Errorf("%w: file too small (%d bytes)", ErrInvalidModel, info.FileSize)
	}

	return nil
}

// ModelDownloadURL returns the download URL for a model.
func ModelDownloadURL(size string) string {
	// Hugging Face URLs for ggml models
	base := "https://huggingface.co/ggerganov/whisper.cpp/resolve/main"
	return fmt.Sprintf("%s/ggml-%s.bin", base, size)
}

// DefaultModelPath returns the default path for a model size.
func DefaultModelPath(size string) string {
	return filepath.Join(config.DataDir(), "models", fmt.Sprintf("ggml-%s.bin", size))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 1; i < len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
