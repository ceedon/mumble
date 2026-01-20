package daemon

import (
	"context"
	"fmt"
	"os"
	"syscall"

	"github.com/ceedon/mumble/internal/config"
)

// Daemon manages the service lifecycle.
type Daemon struct {
	config  *config.Config
	pidFile *PIDFile
	signals *SignalHandler
}

// New creates a new Daemon instance.
func New(cfg *config.Config) *Daemon {
	return &Daemon{
		config:  cfg,
		pidFile: NewPIDFile(cfg.Service.PIDFile),
		signals: NewSignalHandler(),
	}
}

// Start initializes the daemon and acquires the PID file lock.
func (d *Daemon) Start() error {
	if err := d.pidFile.Acquire(); err != nil {
		return err
	}
	return nil
}

// Stop releases resources and removes the PID file.
func (d *Daemon) Stop() error {
	d.signals.Stop()
	return d.pidFile.Release()
}

// PID returns the current process ID.
func (d *Daemon) PID() int {
	return os.Getpid()
}

// PIDPath returns the PID file path.
func (d *Daemon) PIDPath() string {
	return d.pidFile.Path()
}

// WaitForShutdown blocks until a shutdown signal is received.
func (d *Daemon) WaitForShutdown() os.Signal {
	return d.signals.WaitForShutdown()
}

// Context returns a context that is canceled on shutdown.
func (d *Daemon) Context(parent context.Context) (context.Context, context.CancelFunc) {
	return d.signals.WaitForShutdownContext(parent)
}

// Status represents the current daemon status.
type Status struct {
	Running bool
	PID     int
	Stale   bool
}

// GetStatus checks the current daemon status from the PID file.
func GetStatus(pidPath string) (*Status, error) {
	pid, running, err := ReadPID(pidPath)
	if err != nil {
		if err == ErrNotRunning {
			return &Status{Running: false}, nil
		}
		return nil, err
	}

	return &Status{
		Running: running,
		PID:     pid,
		Stale:   !running,
	}, nil
}

// StopRunning sends SIGTERM to the running daemon.
func StopRunning(pidPath string) error {
	status, err := GetStatus(pidPath)
	if err != nil {
		return err
	}

	if !status.Running {
		if status.Stale {
			// Remove stale PID file
			return RemoveStale(pidPath)
		}
		return ErrNotRunning
	}

	// Send SIGTERM
	if err := SendTerm(status.PID); err != nil {
		return fmt.Errorf("failed to send SIGTERM to PID %d: %w", status.PID, err)
	}

	// Remove PID file
	expandedPath := config.ExpandPath(pidPath)
	os.Remove(expandedPath)

	return nil
}

// IsAlreadyRunning checks if another instance is already running.
func IsAlreadyRunning(pidPath string) (bool, int, error) {
	status, err := GetStatus(pidPath)
	if err != nil {
		return false, 0, err
	}

	if status.Stale {
		// Clean up stale PID file
		RemoveStale(pidPath)
		return false, 0, nil
	}

	return status.Running, status.PID, nil
}

// CheckHealth checks if a process is responding to signals.
func CheckHealth(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return process.Signal(syscall.Signal(0)) == nil
}
