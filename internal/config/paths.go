package config

import (
	"os"
	"path/filepath"
	"strings"
)

const AppName = "mumble"

// XDG Base Directory Specification paths
// https://specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html

// ConfigDir returns the XDG config directory for mumble.
// Default: ~/.config/mumble
func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, AppName)
	}
	return filepath.Join(homeDir(), ".config", AppName)
}

// DataDir returns the XDG data directory for mumble.
// Default: ~/.local/share/mumble
func DataDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, AppName)
	}
	return filepath.Join(homeDir(), ".local", "share", AppName)
}

// StateDir returns the XDG state directory for mumble.
// Default: ~/.local/state/mumble
func StateDir() string {
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, AppName)
	}
	return filepath.Join(homeDir(), ".local", "state", AppName)
}

// CacheDir returns the XDG cache directory for mumble.
// Default: ~/.cache/mumble
func CacheDir() string {
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, AppName)
	}
	return filepath.Join(homeDir(), ".cache", AppName)
}

// DefaultConfigPath returns the default config file path.
func DefaultConfigPath() string {
	return filepath.Join(ConfigDir(), "config.toml")
}

// DefaultPIDPath returns the default PID file path.
func DefaultPIDPath() string {
	return filepath.Join(StateDir(), "mumble.pid")
}

// DefaultLogPath returns the default transcription log path.
func DefaultLogPath() string {
	return filepath.Join(StateDir(), "transcription.log")
}

// DefaultModelPath returns the default model file path for the default model size.
func DefaultModelPath() string {
	return ModelPathForSize(DefaultModelSize)
}

// ModelPathForSize returns the model file path for a given model size.
func ModelPathForSize(size string) string {
	return filepath.Join(DataDir(), "models", "ggml-"+size+".bin")
}

// DefaultModelSize is the default whisper model to use.
// Tiny model for low-latency streaming transcription.
const DefaultModelSize = "tiny"

// ValidModelSizes contains all supported whisper model sizes.
var ValidModelSizes = []string{"tiny", "base", "small", "medium", "large"}

// ExpandPath expands ~ to the user's home directory.
func ExpandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(homeDir(), path[2:])
	}
	if path == "~" {
		return homeDir()
	}
	return path
}

// EnsureDir creates a directory and all parent directories if they don't exist.
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// EnsureParentDir creates the parent directory of a file path.
func EnsureParentDir(path string) error {
	return EnsureDir(filepath.Dir(path))
}

func homeDir() string {
	if home := os.Getenv("HOME"); home != "" {
		return home
	}
	// Fallback for systems without HOME set
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return "/"
}
