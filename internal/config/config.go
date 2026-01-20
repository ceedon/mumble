package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Config represents the complete application configuration.
// Matches all sections from config.example.toml.
type Config struct {
	Service       ServiceConfig       `toml:"service"`
	Audio         AudioConfig         `toml:"audio"`
	Whisper       WhisperConfig       `toml:"whisper"`
	Transcription TranscriptionConfig `toml:"transcription"`
	Output        OutputConfig        `toml:"output"`
	API           APIConfig           `toml:"api"`
	Webhooks      WebhooksConfig      `toml:"webhooks"`
	Hotkeys       HotkeysConfig       `toml:"hotkeys"`
}

type ServiceConfig struct {
	PIDFile  string `toml:"pid_file"`
	LogFile  string `toml:"log_file"`
	LogLevel string `toml:"log_level"`
}

type AudioConfig struct {
	Source     string `toml:"source"`
	Device     string `toml:"device"`
	SampleRate int    `toml:"sample_rate"`
	Channels   int    `toml:"channels"`
	BufferSize int    `toml:"buffer_size"`
}

type WhisperConfig struct {
	ModelPath string `toml:"model_path"`
	ModelSize string `toml:"model_size"`
	Language  string `toml:"language"`
	Threads   int    `toml:"threads"`
}

type TranscriptionConfig struct {
	// Classic chunking mode settings
	ChunkSize           int     `toml:"chunk_size"`
	Overlap             int     `toml:"overlap"`
	ConfidenceThreshold float64 `toml:"confidence_threshold"`

	// Streaming mode for low-latency transcription
	Streaming bool `toml:"streaming"` // Enable streaming mode
	StepMs    int  `toml:"step_ms"`   // Transcribe interval (default 3000ms)
	WindowMs  int  `toml:"window_ms"` // Audio window size (default 10000ms)
}

type OutputConfig struct {
	LogFormat         string `toml:"log_format"`
	IncludeTimestamps bool   `toml:"include_timestamps"`
	FileRotation      string `toml:"file_rotation"`
	MaxFileSizeMB     int    `toml:"max_file_size_mb"`
}

type APIConfig struct {
	Enabled   bool   `toml:"enabled"`
	Port      int    `toml:"port"`
	Host      string `toml:"host"`
	AuthToken string `toml:"auth_token"`
}

type WebhooksConfig struct {
	Enabled bool   `toml:"enabled"`
	URL     string `toml:"url"`
	Timeout int    `toml:"timeout"`
}

type HotkeysConfig struct {
	Start        string `toml:"start"`
	Stop         string `toml:"stop"`
	Pause        string `toml:"pause"`
	ToggleSource string `toml:"toggle_source"`
}

// Load reads and parses a TOML configuration file.
// Returns an error if the file cannot be read or parsed.
func Load(path string) (*Config, error) {
	expandedPath := ExpandPath(path)

	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", expandedPath)
	}

	cfg := Default()
	if _, err := toml.DecodeFile(expandedPath, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Resolve computed fields (e.g., model path from model size)
	cfg.Resolve()

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

// LoadOrDefault loads config from path, or returns defaults if file doesn't exist.
func LoadOrDefault(path string) (*Config, error) {
	if path == "" {
		path = DefaultConfigPath()
	}

	expandedPath := ExpandPath(path)

	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		cfg := Default()
		cfg.Resolve()
		return cfg, nil
	}

	return Load(path)
}

// Resolve fills in computed fields based on other configuration values.
// This should be called after loading config from file.
func (c *Config) Resolve() {
	// If ModelPath is empty, derive it from ModelSize
	if c.Whisper.ModelPath == "" {
		c.Whisper.ModelPath = ModelPathForSize(c.Whisper.ModelSize)
	}
}
