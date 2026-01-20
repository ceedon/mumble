package output

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ceedon/mumble/internal/config"
)

// Rotation represents a file rotation strategy.
type Rotation string

const (
	RotationDaily  Rotation = "daily"
	RotationHourly Rotation = "hourly"
	RotationSize   Rotation = "size"
	RotationNone   Rotation = "none"
)

// RotatingFile manages a log file with rotation support.
type RotatingFile struct {
	mu sync.Mutex

	basePath    string
	rotation    Rotation
	maxSizeMB   int
	currentSize int64

	file        *os.File
	currentDate string
	currentHour int
}

// NewRotatingFile creates a new rotating file writer.
func NewRotatingFile(basePath string, rotation Rotation, maxSizeMB int) *RotatingFile {
	return &RotatingFile{
		basePath:  config.ExpandPath(basePath),
		rotation:  rotation,
		maxSizeMB: maxSizeMB,
	}
}

// Write writes data to the file, rotating if necessary.
func (f *RotatingFile) Write(data []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if err := f.ensureOpen(); err != nil {
		return 0, err
	}

	// Check if rotation is needed
	if f.needsRotation(len(data)) {
		if err := f.rotate(); err != nil {
			return 0, err
		}
	}

	n, err := f.file.Write(data)
	if err != nil {
		return n, err
	}

	f.currentSize += int64(n)
	return n, nil
}

// Close closes the file.
func (f *RotatingFile) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.file != nil {
		err := f.file.Close()
		f.file = nil
		return err
	}
	return nil
}

// Sync flushes data to disk.
func (f *RotatingFile) Sync() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.file != nil {
		return f.file.Sync()
	}
	return nil
}

func (f *RotatingFile) ensureOpen() error {
	if f.file != nil {
		return nil
	}

	// Ensure directory exists
	if err := config.EnsureParentDir(f.basePath); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	path := f.currentPath()

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	// Get current file size
	stat, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}

	f.file = file
	f.currentSize = stat.Size()
	f.currentDate = time.Now().Format("2006-01-02")
	f.currentHour = time.Now().Hour()

	return nil
}

func (f *RotatingFile) currentPath() string {
	switch f.rotation {
	case RotationDaily:
		date := time.Now().Format("2006-01-02")
		ext := filepath.Ext(f.basePath)
		base := f.basePath[:len(f.basePath)-len(ext)]
		return fmt.Sprintf("%s-%s%s", base, date, ext)

	case RotationHourly:
		ts := time.Now().Format("2006-01-02-15")
		ext := filepath.Ext(f.basePath)
		base := f.basePath[:len(f.basePath)-len(ext)]
		return fmt.Sprintf("%s-%s%s", base, ts, ext)

	default:
		return f.basePath
	}
}

func (f *RotatingFile) needsRotation(additionalBytes int) bool {
	now := time.Now()

	switch f.rotation {
	case RotationDaily:
		currentDate := now.Format("2006-01-02")
		return currentDate != f.currentDate

	case RotationHourly:
		return now.Hour() != f.currentHour

	case RotationSize:
		maxBytes := int64(f.maxSizeMB) * 1024 * 1024
		return f.currentSize+int64(additionalBytes) > maxBytes

	default:
		return false
	}
}

func (f *RotatingFile) rotate() error {
	// Close current file
	if f.file != nil {
		f.file.Close()
		f.file = nil
	}

	// For size-based rotation, rename the old file
	if f.rotation == RotationSize {
		ts := time.Now().Format("20060102-150405")
		ext := filepath.Ext(f.basePath)
		base := f.basePath[:len(f.basePath)-len(ext)]
		newPath := fmt.Sprintf("%s-%s%s", base, ts, ext)

		if err := os.Rename(f.basePath, newPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to rotate log file: %w", err)
		}
	}

	// Reset state
	f.currentSize = 0

	// Open new file
	return f.ensureOpen()
}

// Path returns the current file path.
func (f *RotatingFile) Path() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.currentPath()
}
