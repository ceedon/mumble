package daemon

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/ceedon/mumble/internal/config"
)

var (
	ErrAlreadyRunning = errors.New("another instance is already running")
	ErrNotRunning     = errors.New("service is not running")
	ErrStalePIDFile   = errors.New("stale PID file detected")
)

// PIDFile manages an atomic PID file with flock-based locking.
// This prevents TOCTOU race conditions when starting the daemon.
type PIDFile struct {
	path string
	file *os.File
}

// NewPIDFile creates a new PIDFile manager.
func NewPIDFile(path string) *PIDFile {
	return &PIDFile{
		path: config.ExpandPath(path),
	}
}

// Acquire attempts to acquire an exclusive lock on the PID file.
// Returns ErrAlreadyRunning if another process holds the lock.
func (p *PIDFile) Acquire() error {
	// Ensure parent directory exists
	if err := config.EnsureParentDir(p.path); err != nil {
		return fmt.Errorf("failed to create PID directory: %w", err)
	}

	// Open or create the PID file
	file, err := os.OpenFile(p.path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("failed to open PID file: %w", err)
	}

	// Try to acquire an exclusive, non-blocking lock
	err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return ErrAlreadyRunning
		}
		return fmt.Errorf("failed to lock PID file: %w", err)
	}

	// Write our PID
	if err := file.Truncate(0); err != nil {
		file.Close()
		return fmt.Errorf("failed to truncate PID file: %w", err)
	}

	pid := os.Getpid()
	if _, err := file.WriteString(strconv.Itoa(pid)); err != nil {
		file.Close()
		return fmt.Errorf("failed to write PID: %w", err)
	}

	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("failed to sync PID file: %w", err)
	}

	p.file = file
	return nil
}

// Release releases the lock and removes the PID file.
func (p *PIDFile) Release() error {
	if p.file == nil {
		return nil
	}

	// Unlock
	syscall.Flock(int(p.file.Fd()), syscall.LOCK_UN)
	p.file.Close()
	p.file = nil

	// Remove the file
	return os.Remove(p.path)
}

// Path returns the PID file path.
func (p *PIDFile) Path() string {
	return p.path
}

// ReadPID reads the PID from an existing PID file without acquiring a lock.
// Returns the PID and whether the process is actually running.
func ReadPID(path string) (int, bool, error) {
	expandedPath := config.ExpandPath(path)

	data, err := os.ReadFile(expandedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, ErrNotRunning
		}
		return 0, false, fmt.Errorf("failed to read PID file: %w", err)
	}

	pidStr := strings.TrimSpace(string(data))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		return 0, false, fmt.Errorf("invalid PID in file: %w", err)
	}

	running := isProcessRunning(pid)
	return pid, running, nil
}

// isProcessRunning checks if a process with the given PID is running.
func isProcessRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// Send signal 0 to check if process exists
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

// RemoveStale removes a stale PID file (where the process is no longer running).
func RemoveStale(path string) error {
	expandedPath := config.ExpandPath(path)

	pid, running, err := ReadPID(path)
	if err != nil {
		if errors.Is(err, ErrNotRunning) {
			return nil // Already gone
		}
		return err
	}

	if running {
		return fmt.Errorf("process %d is still running", pid)
	}

	return os.Remove(expandedPath)
}
