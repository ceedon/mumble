package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/ceedon/mumble/internal/daemon"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show service status",
	Run:   runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) {
	cfg := mustLoadConfig()

	status, err := daemon.GetStatus(cfg.Service.PIDFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error checking daemon status: %v\n", err)
		os.Exit(1)
	}

	if status.Running {
		fmt.Printf("Mumble is running (PID %d)\n", status.PID)
		return
	}

	if status.Stale {
		fmt.Printf("Mumble PID file exists but process %d is not running\n", status.PID)
		fmt.Println("Removing stale PID file...")
		if err := daemon.RemoveStale(cfg.Service.PIDFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error removing stale PID file: %v\n", err)
		}
		return
	}

	fmt.Println("Mumble is not running")
}
