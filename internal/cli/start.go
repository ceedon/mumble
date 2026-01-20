package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ceedon/mumble/internal/config"
	"github.com/ceedon/mumble/internal/daemon"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start transcription service",
	Run:   runStart,
}

func init() {
	rootCmd.AddCommand(startCmd)
}

func runStart(cmd *cobra.Command, args []string) {
	cfg := mustLoadConfig()

	fmt.Printf("Using config file: %s\n", configPath())
	fmt.Printf("Audio source: %s, Device: %s, Sample rate: %d Hz\n",
		cfg.Audio.Source, cfg.Audio.Device, cfg.Audio.SampleRate)

	// Check if already running
	running, pid, err := daemon.IsAlreadyRunning(cfg.Service.PIDFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error checking daemon status: %v\n", err)
		os.Exit(1)
	}
	if running {
		fmt.Printf("Mumble is already running (PID %d)\n", pid)
		os.Exit(1)
	}

	// Create and start daemon
	d := daemon.New(cfg)
	if err := d.Start(); err != nil {
		if err == daemon.ErrAlreadyRunning {
			fmt.Println("Mumble is already running")
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Error starting daemon: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Mumble service started (PID %d)\n", d.PID())
	fmt.Printf("PID file: %s\n", d.PIDPath())
	fmt.Printf("Log file: %s\n", config.ExpandPath(cfg.Service.LogFile))

	// Run the main service loop
	runService(d, cfg)
}

func runService(d *daemon.Daemon, cfg *config.Config) {
	ctx, cancel := d.Context(context.Background())
	defer cancel()
	defer d.Stop()

	fmt.Println("Service running (press Ctrl+C to stop)...")

	// TODO: Initialize and run the actual pipeline here:
	// 1. Audio capture from PipeWire/PulseAudio/ALSA
	// 2. Ring buffer for audio chunks
	// 3. Whisper transcription
	// 4. Output writer

	// For now, just wait for shutdown signal
	<-ctx.Done()

	fmt.Println("\nShutting down...")
}
