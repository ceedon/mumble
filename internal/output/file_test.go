package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewRotatingFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationNone, 10)

	if rf == nil {
		t.Fatal("NewRotatingFile returned nil")
	}
	if rf.basePath != path {
		t.Errorf("basePath mismatch: got %q, want %q", rf.basePath, path)
	}
	if rf.rotation != RotationNone {
		t.Errorf("rotation mismatch: got %q, want %q", rf.rotation, RotationNone)
	}
	if rf.maxSizeMB != 10 {
		t.Errorf("maxSizeMB mismatch: got %d, want 10", rf.maxSizeMB)
	}
}

func TestRotatingFile_Write_CreatesFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationNone, 10)
	defer rf.Close()

	n, err := rf.Write([]byte("hello world\n"))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if n != 12 {
		t.Errorf("Write returned %d, want 12", n)
	}

	// Verify file exists and has content
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}
	if string(data) != "hello world\n" {
		t.Errorf("File content mismatch: got %q", data)
	}
}

func TestRotatingFile_Write_CreatesParentDirs(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "subdir", "nested", "test.log")

	rf := NewRotatingFile(path, RotationNone, 10)
	defer rf.Close()

	_, err := rf.Write([]byte("test"))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("File should have been created with parent directories")
	}
}

func TestRotatingFile_Write_AppendsToExisting(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationNone, 10)
	defer rf.Close()

	rf.Write([]byte("line 1\n"))
	rf.Write([]byte("line 2\n"))

	data, _ := os.ReadFile(path)
	if string(data) != "line 1\nline 2\n" {
		t.Errorf("Expected appended content, got %q", data)
	}
}

func TestRotatingFile_Close(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationNone, 10)
	rf.Write([]byte("test"))

	if err := rf.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Close again should not error
	if err := rf.Close(); err != nil {
		t.Errorf("Second Close should not error: %v", err)
	}
}

func TestRotatingFile_SizeRotation(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	// Use tiny max size (1 byte essentially) for testing
	rf := &RotatingFile{
		basePath:  path,
		rotation:  RotationSize,
		maxSizeMB: 0, // Will trigger on any write due to 0 MB threshold
	}
	defer rf.Close()

	// First write creates the file
	rf.Write([]byte("first"))

	// Manually set size to trigger rotation
	rf.mu.Lock()
	rf.currentSize = 1024 * 1024 // 1 MB
	rf.mu.Unlock()

	// Second write should trigger rotation
	rf.Write([]byte("second"))

	// Check that rotated file exists (should have timestamp)
	files, _ := filepath.Glob(filepath.Join(tmpDir, "test-*.log"))
	if len(files) < 1 {
		t.Error("Expected at least one rotated file")
	}

	// Original file should still exist and contain "second"
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "second") {
		t.Error("Current file should contain new content")
	}
}

func TestRotatingFile_DailyRotation(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationDaily, 10)
	defer rf.Close()

	// First write
	rf.Write([]byte("day 1"))

	// Manually change the date to simulate day change
	rf.mu.Lock()
	rf.currentDate = "2020-01-01" // Old date
	rf.mu.Unlock()

	// This write should trigger rotation
	rf.Write([]byte("day 2"))

	// Check that rotated file exists
	files, _ := filepath.Glob(filepath.Join(tmpDir, "test-2020-01-01.log"))
	if len(files) != 1 {
		t.Errorf("Expected 1 rotated file with date, got %d", len(files))
	}
}

func TestRotatingFile_HourlyRotation(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationHourly, 10)
	defer rf.Close()

	// First write
	rf.Write([]byte("hour 1"))

	// Manually change the hour to simulate hour change
	rf.mu.Lock()
	rf.currentHour = (time.Now().Hour() + 23) % 24 // Different hour
	rf.mu.Unlock()

	// This write should trigger rotation
	rf.Write([]byte("hour 2"))

	// Check that a rotated file exists
	files, _ := filepath.Glob(filepath.Join(tmpDir, "test-*-*.log"))
	if len(files) < 1 {
		t.Error("Expected at least one rotated file with timestamp")
	}
}

func TestRotatingFile_NoRotation(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationNone, 0)
	defer rf.Close()

	// Write lots of data
	for i := 0; i < 100; i++ {
		rf.Write([]byte("line of data\n"))
	}

	// Should only be one file
	files, _ := filepath.Glob(filepath.Join(tmpDir, "test*.log"))
	if len(files) != 1 {
		t.Errorf("Expected exactly 1 file with no rotation, got %d", len(files))
	}
}

func TestRotatingFile_NeedsRotation_Size(t *testing.T) {
	rf := &RotatingFile{
		rotation:    RotationSize,
		maxSizeMB:   1,
		currentSize: 500 * 1024, // 500 KB
	}

	// Should not need rotation (under 1MB)
	if rf.needsRotation(400 * 1024) {
		t.Error("Should not need rotation when under threshold")
	}

	// Should need rotation (over 1MB)
	if !rf.needsRotation(600 * 1024) {
		t.Error("Should need rotation when over threshold")
	}
}

func TestRotatingFile_NeedsRotation_Daily(t *testing.T) {
	rf := &RotatingFile{
		rotation:    RotationDaily,
		currentDate: "2024-01-01",
	}

	// Same day - no rotation
	today := time.Now().Format("2006-01-02")
	rf.currentDate = today

	if rf.needsRotation(0) {
		t.Error("Should not need rotation on same day")
	}

	// Different day - needs rotation
	rf.currentDate = "2020-01-01"
	if !rf.needsRotation(0) {
		t.Error("Should need rotation on different day")
	}
}

func TestRotatingFile_NeedsRotation_Hourly(t *testing.T) {
	rf := &RotatingFile{
		rotation:    RotationHourly,
		currentHour: time.Now().Hour(),
	}

	// Same hour - no rotation
	if rf.needsRotation(0) {
		t.Error("Should not need rotation in same hour")
	}

	// Different hour - needs rotation
	rf.currentHour = (time.Now().Hour() + 1) % 24
	if !rf.needsRotation(0) {
		t.Error("Should need rotation in different hour")
	}
}

func TestRotatingFile_Concurrent(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")

	rf := NewRotatingFile(path, RotationNone, 10)
	defer rf.Close()

	done := make(chan struct{})

	// Start multiple goroutines writing
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				rf.Write([]byte("test line\n"))
			}
			done <- struct{}{}
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify file exists and has content
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	lines := strings.Count(string(data), "test line")
	if lines != 1000 {
		t.Errorf("Expected 1000 lines, got %d", lines)
	}
}

func TestRotatingFile_ExpandsTilde(t *testing.T) {
	rf := NewRotatingFile("~/test.log", RotationNone, 10)

	if rf.basePath == "~/test.log" {
		t.Error("Tilde was not expanded")
	}
	if rf.basePath[0] != '/' {
		t.Error("Path should be absolute after expansion")
	}
}
