package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ceedon/mumble/internal/config"
	"github.com/ceedon/mumble/internal/daemon"
	"github.com/ceedon/mumble/internal/output"
	"github.com/ceedon/mumble/internal/pipeline"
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

	// Create output writer
	logPath := config.ExpandPath(cfg.Service.LogFile)
	writer := output.NewWriter(&cfg.Output, logPath)
	writer.AddWriter(os.Stdout) // Also print to stdout
	defer writer.Close()

	// Create and initialize pipeline
	p := pipeline.New(cfg)
	p.SetResultHandler(writer.ResultHandler())

	fmt.Printf("Loading whisper model: %s\n", cfg.Whisper.ModelPath)
	if err := p.Initialize(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize pipeline: %v\n", err)
		return
	}
	defer p.Close()

	// Start the pipeline
	if err := p.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start pipeline: %v\n", err)
		return
	}

	fmt.Println("Service running (press Ctrl+C to stop)...")
	fmt.Printf("Transcribing from: %s\n", cfg.Audio.Device)
	fmt.Printf("Output: %s\n", logPath)

	// Wait for shutdown signal
	<-ctx.Done()

	fmt.Println("\nShutting down...")
}
