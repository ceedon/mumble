package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ceedon/mumble/internal/config"
)

var (
	// Version is set at build time via ldflags.
	Version = "dev"

	// cfgFile is the path to the config file.
	cfgFile string

	// cfg holds the loaded configuration.
	cfg *config.Config
)

// rootCmd is the base command for mumble.
var rootCmd = &cobra.Command{
	Use:   "mumble",
	Short: "Real-time audio transcription service",
	Long: `Mumble is a real-time audio transcription service for Linux
using Whisper model with support for PipeWire, PulseAudio, and ALSA.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Mumble - Real-time audio transcription service")
		fmt.Printf("Version: %s\n", Version)
		fmt.Println("\nUse 'mumble --help' for usage information.")
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ~/.config/mumble/config.toml)")
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// SetVersion sets the version string (called from main).
func SetVersion(v string) {
	Version = v
}

// loadConfig loads the configuration file.
func loadConfig() (*config.Config, error) {
	path := cfgFile
	if path == "" {
		path = config.DefaultConfigPath()
	}

	return config.LoadOrDefault(path)
}

// mustLoadConfig loads config or exits with an error.
func mustLoadConfig() *config.Config {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}
	return cfg
}

// configPath returns the effective config path.
func configPath() string {
	if cfgFile != "" {
		return config.ExpandPath(cfgFile)
	}
	return config.DefaultConfigPath()
}
