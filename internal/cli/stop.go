package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ceedon/mumble/internal/daemon"
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop transcription service",
	Run:   runStop,
}

func init() {
	rootCmd.AddCommand(stopCmd)
}

func runStop(cmd *cobra.Command, args []string) {
	cfg := mustLoadConfig()

	status, err := daemon.GetStatus(cfg.Service.PIDFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error checking daemon status: %v\n", err)
		os.Exit(1)
	}

	if !status.Running && !status.Stale {
		fmt.Println("Mumble is not running")
		return
	}

	if status.Stale {
		fmt.Printf("Removing stale PID file (process %d is not running)\n", status.PID)
		if err := daemon.RemoveStale(cfg.Service.PIDFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error removing stale PID file: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Stop the running daemon
	if err := daemon.StopRunning(cfg.Service.PIDFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping daemon: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Mumble service stopped (PID %d)\n", status.PID)
}
