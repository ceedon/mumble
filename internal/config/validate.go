package config

import (
	"errors"
	"fmt"
	"os"
)

// Validate checks the configuration for errors.
func (c *Config) Validate() error {
	var errs []error

	if err := c.Audio.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("audio: %w", err))
	}

	if err := c.Whisper.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("whisper: %w", err))
	}

	if err := c.Transcription.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("transcription: %w", err))
	}

	if err := c.Output.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("output: %w", err))
	}

	if err := c.API.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("api: %w", err))
	}

	if err := c.Service.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("service: %w", err))
	}

	return errors.Join(errs...)
}

func (c *ServiceConfig) Validate() error {
	validLogLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("invalid log_level %q: must be debug, info, warn, or error", c.LogLevel)
	}
	return nil
}

func (c *AudioConfig) Validate() error {
	if c.SampleRate != 16000 {
		return fmt.Errorf("sample_rate must be 16000 (whisper requirement), got %d", c.SampleRate)
	}
	if c.Channels < 1 || c.Channels > 2 {
		return fmt.Errorf("channels must be 1 or 2, got %d", c.Channels)
	}
	if c.BufferSize < 512 || c.BufferSize > 65536 {
		return fmt.Errorf("buffer_size must be between 512 and 65536, got %d", c.BufferSize)
	}
	validSources := map[string]bool{
		"pipewire":   true,
		"pulseaudio": true,
		"alsa":       true,
	}
	if !validSources[c.Source] {
		return fmt.Errorf("invalid source %q: must be pipewire, pulseaudio, or alsa", c.Source)
	}
	return nil
}

func (c *WhisperConfig) Validate() error {
	if c.Threads < 1 || c.Threads > 64 {
		return fmt.Errorf("threads must be between 1 and 64, got %d", c.Threads)
	}
	validSizes := map[string]bool{
		"tiny":   true,
		"base":   true,
		"small":  true,
		"medium": true,
		"large":  true,
	}
	if !validSizes[c.ModelSize] {
		return fmt.Errorf("invalid model_size %q: must be tiny, base, small, medium, or large", c.ModelSize)
	}
	return nil
}

// ValidateModelExists checks if the model file exists.
// Called separately since this is a runtime check, not a config validation.
func (c *WhisperConfig) ValidateModelExists() error {
	path := ExpandPath(c.ModelPath)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("model file not found: %s\nDownload with: mumble download-model %s", path, c.ModelSize)
	}
	return nil
}

func (c *TranscriptionConfig) Validate() error {
	if c.ConfidenceThreshold < 0 || c.ConfidenceThreshold > 1 {
		return fmt.Errorf("confidence_threshold must be between 0 and 1, got %f", c.ConfidenceThreshold)
	}

	if c.Streaming {
		// Validate streaming mode parameters
		if c.StepMs < 500 || c.StepMs > 10000 {
			return fmt.Errorf("step_ms must be between 500 and 10000, got %d", c.StepMs)
		}
		if c.WindowMs < 3000 || c.WindowMs > 30000 {
			return fmt.Errorf("window_ms must be between 3000 and 30000, got %d", c.WindowMs)
		}
		if c.StepMs >= c.WindowMs {
			return fmt.Errorf("step_ms (%d) must be less than window_ms (%d)", c.StepMs, c.WindowMs)
		}
	} else {
		// Validate classic chunking mode parameters
		if c.ChunkSize < 5 || c.ChunkSize > 30 {
			return fmt.Errorf("chunk_size must be between 5 and 30 seconds, got %d", c.ChunkSize)
		}
		if c.Overlap < 0 || c.Overlap >= c.ChunkSize {
			return fmt.Errorf("overlap must be between 0 and chunk_size-1, got %d", c.Overlap)
		}
	}

	return nil
}

func (c *OutputConfig) Validate() error {
	validFormats := map[string]bool{
		"text": true,
		"json": true,
		"srt":  true,
		"vtt":  true,
	}
	if !validFormats[c.LogFormat] {
		return fmt.Errorf("invalid log_format %q: must be text, json, srt, or vtt", c.LogFormat)
	}
	validRotations := map[string]bool{
		"daily":  true,
		"hourly": true,
		"size":   true,
		"none":   true,
	}
	if !validRotations[c.FileRotation] {
		return fmt.Errorf("invalid file_rotation %q: must be daily, hourly, size, or none", c.FileRotation)
	}
	if c.MaxFileSizeMB < 1 || c.MaxFileSizeMB > 10000 {
		return fmt.Errorf("max_file_size_mb must be between 1 and 10000, got %d", c.MaxFileSizeMB)
	}
	return nil
}

func (c *APIConfig) Validate() error {
	if c.Enabled {
		if c.Port < 1 || c.Port > 65535 {
			return fmt.Errorf("port must be between 1 and 65535, got %d", c.Port)
		}
		if c.Host == "" {
			return errors.New("host cannot be empty when API is enabled")
		}
	}
	return nil
}
