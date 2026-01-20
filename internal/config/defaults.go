package config

// Default returns a Config with sensible defaults.
func Default() *Config {
	return &Config{
		Service: ServiceConfig{
			PIDFile:  DefaultPIDPath(),
			LogFile:  DefaultLogPath(),
			LogLevel: "info",
		},
		Audio: AudioConfig{
			Source:     "pipewire",
			Device:     "default",
			SampleRate: 16000,
			Channels:   1,
			BufferSize: 3072,
		},
		Whisper: WhisperConfig{
			ModelPath: "", // Resolved from ModelSize if empty
			ModelSize: DefaultModelSize,
			Language:  "auto",
			Threads:   4,
		},
		Transcription: TranscriptionConfig{
			ChunkSize:           30,
			Overlap:             5,
			ConfidenceThreshold: 0.5,
			Streaming:           true,  // Streaming mode for low-latency
			StepMs:              3000,  // Transcribe every 3 seconds
			WindowMs:            10000, // Use 10-second audio window
		},
		Output: OutputConfig{
			LogFormat:         "text",
			IncludeTimestamps: true,
			FileRotation:      "daily",
			MaxFileSizeMB:     100,
		},
		API: APIConfig{
			Enabled:   false,
			Port:      8080,
			Host:      "127.0.0.1",
			AuthToken: "",
		},
		Webhooks: WebhooksConfig{
			Enabled: false,
			URL:     "",
			Timeout: 5000,
		},
		Hotkeys: HotkeysConfig{
			Start:        "Ctrl+Alt+R",
			Stop:         "Ctrl+Alt+S",
			Pause:        "Ctrl+Alt+P",
			ToggleSource: "Ctrl+Alt+M",
		},
	}
}
