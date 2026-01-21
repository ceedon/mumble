package daemon

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestPIDFile_Acquire_CreatesFile(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	pf := NewPIDFile(pidPath)
	if err := pf.Acquire(); err != nil {
		t.Fatalf("Acquire failed: %v", err)
	}
	defer pf.Release()

	// Verify file exists and contains our PID
	data, err := os.ReadFile(pidPath)
	if err != nil {
		t.Fatalf("Failed to read PID file: %v", err)
	}

	gotPID, err := strconv.Atoi(string(data))
	if err != nil {
		t.Fatalf("Invalid PID in file: %v", err)
	}

	if gotPID != os.Getpid() {
		t.Errorf("PID mismatch: got %d, want %d", gotPID, os.Getpid())
	}
}

func TestPIDFile_Acquire_Exclusive(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// First acquire should succeed
	pf1 := NewPIDFile(pidPath)
	if err := pf1.Acquire(); err != nil {
		t.Fatalf("First Acquire failed: %v", err)
	}
	defer pf1.Release()

	// Second acquire should fail with ErrAlreadyRunning
	pf2 := NewPIDFile(pidPath)
	err := pf2.Acquire()
	if err != ErrAlreadyRunning {
		t.Errorf("Expected ErrAlreadyRunning, got: %v", err)
	}
}

func TestPIDFile_Release(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	pf := NewPIDFile(pidPath)
	if err := pf.Acquire(); err != nil {
		t.Fatalf("Acquire failed: %v", err)
	}

	if err := pf.Release(); err != nil {
		t.Fatalf("Release failed: %v", err)
	}

	// Verify file is removed
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Errorf("PID file should be removed after Release")
	}
}

func TestPIDFile_Release_Nil(t *testing.T) {
	pf := NewPIDFile("/nonexistent/path.pid")
	// Release on unacquired PIDFile should not error
	if err := pf.Release(); err != nil {
		t.Errorf("Release on nil file should not error: %v", err)
	}
}

func TestPIDFile_Path(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	pf := NewPIDFile(pidPath)
	if pf.Path() != pidPath {
		t.Errorf("Path mismatch: got %q, want %q", pf.Path(), pidPath)
	}
}

func TestPIDFile_ExpandsTilde(t *testing.T) {
	// This test verifies ~ expansion works
	pf := NewPIDFile("~/test.pid")
	path := pf.Path()

	if path == "~/test.pid" {
		t.Error("Tilde was not expanded")
	}
	if path[0] != '/' {
		t.Error("Path should be absolute after expansion")
	}
}

func TestReadPID_NotExists(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "nonexistent.pid")

	_, _, err := ReadPID(pidPath)
	if err != ErrNotRunning {
		t.Errorf("Expected ErrNotRunning, got: %v", err)
	}
}

func TestReadPID_CurrentProcess(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write our own PID to the file
	currentPID := os.Getpid()
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(currentPID)), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	pid, running, err := ReadPID(pidPath)
	if err != nil {
		t.Fatalf("ReadPID failed: %v", err)
	}

	if pid != currentPID {
		t.Errorf("PID mismatch: got %d, want %d", pid, currentPID)
	}

	if !running {
		t.Error("Current process should be detected as running")
	}
}

func TestReadPID_InvalidPID(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	if err := os.WriteFile(pidPath, []byte("not-a-number"), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	_, _, err := ReadPID(pidPath)
	if err == nil {
		t.Error("Expected error for invalid PID")
	}
}

func TestReadPID_StalePID(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write a PID that doesn't exist (very high number)
	stalePID := 4000000
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(stalePID)), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	pid, running, err := ReadPID(pidPath)
	if err != nil {
		t.Fatalf("ReadPID failed: %v", err)
	}

	if pid != stalePID {
		t.Errorf("PID mismatch: got %d, want %d", pid, stalePID)
	}

	if running {
		t.Error("Non-existent PID should not be detected as running")
	}
}

func TestRemoveStale_NotExists(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "nonexistent.pid")

	// Should not error if file doesn't exist
	if err := RemoveStale(pidPath); err != nil {
		t.Errorf("RemoveStale should not error for nonexistent file: %v", err)
	}
}

func TestRemoveStale_StaleFile(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write a stale PID
	stalePID := 4000000
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(stalePID)), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	if err := RemoveStale(pidPath); err != nil {
		t.Fatalf("RemoveStale failed: %v", err)
	}

	// Verify file is removed
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Error("Stale PID file should be removed")
	}
}

func TestRemoveStale_RunningProcess(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write our own PID (a running process)
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	err := RemoveStale(pidPath)
	if err == nil {
		t.Error("RemoveStale should error for running process")
	}

	// File should still exist
	if _, err := os.Stat(pidPath); os.IsNotExist(err) {
		t.Error("PID file should not be removed for running process")
	}
}

func TestGetStatus_NotRunning(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "nonexistent.pid")

	status, err := GetStatus(pidPath)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	if status.Running {
		t.Error("Status should show not running")
	}
}

func TestGetStatus_Running(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write our own PID
	currentPID := os.Getpid()
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(currentPID)), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	status, err := GetStatus(pidPath)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	if !status.Running {
		t.Error("Status should show running")
	}
	if status.PID != currentPID {
		t.Errorf("PID mismatch: got %d, want %d", status.PID, currentPID)
	}
	if status.Stale {
		t.Error("Status should not be stale for running process")
	}
}

func TestGetStatus_Stale(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write a stale PID
	stalePID := 4000000
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(stalePID)), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	status, err := GetStatus(pidPath)
	if err != nil {
		t.Fatalf("GetStatus failed: %v", err)
	}

	if status.Running {
		t.Error("Status should show not running")
	}
	if status.PID != stalePID {
		t.Errorf("PID mismatch: got %d, want %d", status.PID, stalePID)
	}
	if !status.Stale {
		t.Error("Status should be stale for non-running process")
	}
}

func TestIsAlreadyRunning_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "nonexistent.pid")

	running, _, err := IsAlreadyRunning(pidPath)
	if err != nil {
		t.Fatalf("IsAlreadyRunning failed: %v", err)
	}

	if running {
		t.Error("Should not be running when no PID file exists")
	}
}

func TestIsAlreadyRunning_Running(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write our own PID
	currentPID := os.Getpid()
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(currentPID)), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	running, pid, err := IsAlreadyRunning(pidPath)
	if err != nil {
		t.Fatalf("IsAlreadyRunning failed: %v", err)
	}

	if !running {
		t.Error("Should be running")
	}
	if pid != currentPID {
		t.Errorf("PID mismatch: got %d, want %d", pid, currentPID)
	}
}

func TestIsAlreadyRunning_StaleCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	pidPath := filepath.Join(tmpDir, "test.pid")

	// Write a stale PID
	if err := os.WriteFile(pidPath, []byte("4000000"), 0644); err != nil {
		t.Fatalf("Failed to write PID file: %v", err)
	}

	running, _, err := IsAlreadyRunning(pidPath)
	if err != nil {
		t.Fatalf("IsAlreadyRunning failed: %v", err)
	}

	if running {
		t.Error("Should not be running for stale PID")
	}

	// Stale file should be cleaned up
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Error("Stale PID file should be removed")
	}
}
