package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ceedon/mumble/internal/audio"
	"github.com/ceedon/mumble/internal/config"
	"github.com/ceedon/mumble/internal/whisper"
)

var (
	configureDevice string
	configureList   bool
)

var configureCmd = &cobra.Command{
	Use:   "configure",
	Short: "Auto-detect working audio input device",
	Long: `Cycles through available audio input devices, capturing audio from each
and running transcription until it finds one that produces meaningful output.

The command will prompt you to speak into each device and automatically
detect which one is working.`,
	Run: runConfigure,
}

func init() {
	configureCmd.Flags().StringVarP(&configureDevice, "device", "d", "", "Test a specific device only")
	configureCmd.Flags().BoolVarP(&configureList, "list", "l", false, "List available devices and exit")
	rootCmd.AddCommand(configureCmd)
}

func runConfigure(cmd *cobra.Command, args []string) {
	cfg := mustLoadConfig()

	// List available devices
	devices, err := audio.ListDevices()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing devices: %v\n", err)
		os.Exit(1)
	}

	// Handle --list flag
	if configureList {
		fmt.Printf("Available audio input devices (%d):\n", len(devices))
		for i, dev := range devices {
			fmt.Printf("  %d. %s\n", i+1, dev)
		}
		return
	}

	fmt.Println("Mumble Audio Configuration")
	fmt.Println("==========================")
	fmt.Println()

	// Handle --device flag
	if configureDevice != "" {
		devices = []string{configureDevice}
		fmt.Printf("Testing specific device: %s\n", configureDevice)
	} else {
		fmt.Printf("Found %d audio input device(s):\n", len(devices))
		for i, dev := range devices {
			fmt.Printf("  %d. %s\n", i+1, dev)
		}
	}
	fmt.Println()

	// Load whisper model
	fmt.Printf("Loading whisper model (%s)...\n", cfg.Whisper.ModelSize)
	transcriber := whisper.NewTranscriberFromConfig(&cfg.Whisper)
	if err := transcriber.Load(cfg.Whisper.ModelPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading model: %v\n", err)
		fmt.Fprintf(os.Stderr, "Download with: make model-download-%s\n", cfg.Whisper.ModelSize)
		os.Exit(1)
	}
	defer transcriber.Close()
	fmt.Println("Model loaded.")
	fmt.Println()

	// Test each device
	var workingDevice string
	for _, device := range devices {
		fmt.Printf("Testing device: %s\n", device)
		fmt.Println("  Please speak clearly for 3 seconds...")

		result, err := testDevice(cfg, device, transcriber)
		if err != nil {
			fmt.Printf("  Error: %v\n", err)
			continue
		}

		if result != "" {
			fmt.Printf("  Detected: \"%s\"\n", result)
			workingDevice = device
			break
		} else {
			fmt.Println("  No speech detected.")
		}
		fmt.Println()
	}

	if workingDevice == "" {
		fmt.Println()
		fmt.Println("No working device found.")
		fmt.Println("Please check that:")
		fmt.Println("  - Your microphone is connected")
		fmt.Println("  - Your microphone is not muted")
		fmt.Println("  - You have permission to access audio devices")
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("=========================================")
	fmt.Printf("Working device found: %s\n", workingDevice)
	fmt.Println("=========================================")
	fmt.Println()
	fmt.Println("To use this device, add to your config file:")
	fmt.Printf("  ~/.config/mumble/config.toml\n\n")
	fmt.Println("[audio]")
	fmt.Printf("device = \"%s\"\n", workingDevice)
}

// testDevice captures audio from a device and attempts transcription.
// Returns the transcribed text if speech is detected, empty string otherwise.
func testDevice(cfg *config.Config, device string, transcriber whisper.Transcriber) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create capturer
	capturer, err := audio.NewCapturer(audio.Backend(cfg.Audio.Source))
	if err != nil {
		return "", fmt.Errorf("create capturer: %w", err)
	}

	// Open device
	format := audio.Format{
		SampleRate: cfg.Audio.SampleRate,
		Channels:   cfg.Audio.Channels,
		BitDepth:   16,
	}
	if err := capturer.Open(device, format); err != nil {
		return "", fmt.Errorf("open device: %w", err)
	}
	defer capturer.Close()

	// Capture audio for 3 seconds
	samples := make(chan []float32, 32)
	go func() {
		capturer.Start(ctx, samples)
	}()

	// Collect samples
	var allSamples []float32
	captureTime := 3 * time.Second
	deadline := time.After(captureTime)

capture:
	for {
		select {
		case chunk, ok := <-samples:
			if !ok {
				break capture
			}
			allSamples = append(allSamples, chunk...)
		case <-deadline:
			break capture
		case <-ctx.Done():
			break capture
		}
	}

	// Stop capture
	capturer.Stop()

	if len(allSamples) < cfg.Audio.SampleRate { // Less than 1 second
		return "", fmt.Errorf("insufficient audio captured (%d samples)", len(allSamples))
	}

	// Transcribe
	result, err := transcriber.Transcribe(ctx, allSamples)
	if err != nil {
		return "", fmt.Errorf("transcription: %w", err)
	}

	// Check if result is meaningful
	if result.Text == "" || result.IsPlaceholder() {
		return "", nil
	}

	return strings.TrimSpace(result.Text), nil
}
