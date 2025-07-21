package services

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// SingleInstanceService ensures only one instance of the application runs
type SingleInstanceService struct {
	lockFile string
	logger   *LoggingService
}

// NewSingleInstanceService creates a new single instance service
func NewSingleInstanceService(logger *LoggingService) *SingleInstanceService {
	homeDir, _ := os.UserHomeDir()

	var lockDir string
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			lockDir = filepath.Join(appData, "VpnChanger")
		} else {
			lockDir = filepath.Join(homeDir, "AppData", "Roaming", "VpnChanger")
		}
	} else {
		lockDir = filepath.Join(homeDir, ".local", "share", "vpn-changer")
	}

	if err := os.MkdirAll(lockDir, 0755); err != nil {
		logger.Error("Failed to create lock directory", err)
	}

	return &SingleInstanceService{
		lockFile: filepath.Join(lockDir, "vpn-changer.lock"),
		logger:   logger,
	}
}

// TryLock attempts to acquire the single instance lock
func (sis *SingleInstanceService) TryLock() bool {
	// Try to create the lock file exclusively
	file, err := os.OpenFile(sis.lockFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		// Lock file exists, check if the process is still running
		return sis.checkAndCleanupStale()
	}

	// Write current process ID to lock file
	if _, err := fmt.Fprintf(file, "%d\n", os.Getpid()); err != nil {
		sis.logger.Error("Failed to write PID to lock file", err)
	}
	if err := file.Close(); err != nil {
		sis.logger.Error("Failed to close lock file", err)
	}

	sis.logger.Info(fmt.Sprintf("Acquired single instance lock: %s", sis.lockFile))
	return true
}

// checkAndCleanupStale checks if the existing lock is stale and cleans it up if necessary
func (sis *SingleInstanceService) checkAndCleanupStale() bool {
	// Read the existing lock file
	data, err := os.ReadFile(sis.lockFile)
	if err != nil {
		return false
	}

	var pid int
	if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
		// Invalid lock file, remove it
		sis.cleanup()
		return sis.TryLock()
	}

	// Check if the process is still running
	if !sis.isProcessRunning(pid) {
		sis.logger.Info(fmt.Sprintf("Cleaning up stale lock file (PID %d no longer running)", pid))
		sis.cleanup()
		return sis.TryLock()
	}

	sis.logger.Info(fmt.Sprintf("Another instance is already running (PID %d)", pid))
	return false
}

// isProcessRunning checks if a process with the given PID is running
func (sis *SingleInstanceService) isProcessRunning(pid int) bool {
	// Simple cross-platform process check using os.FindProcess
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// On Unix-like systems, send signal 0 to test if process exists
	// On Windows, FindProcess always succeeds so we'll rely on the lock file mechanism
	if runtime.GOOS == "windows" {
		// On Windows, we'll assume the process exists if we found it
		// This is a simplified approach - in production you might want to use Windows APIs
		return true
	} else {
		// On Unix systems, use Signal(0) to test existence
		err = process.Signal(os.Signal(nil))
		return err == nil
	}
}

// WaitForPreviousInstance waits for the previous instance to exit
func (sis *SingleInstanceService) WaitForPreviousInstance(maxWait time.Duration) bool {
	start := time.Now()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		if sis.TryLock() {
			return true
		}

		if time.Since(start) > maxWait {
			return false
		}
	}
	return false
}

// Release releases the single instance lock
func (sis *SingleInstanceService) Release() {
	sis.cleanup()
	sis.logger.Info("Released single instance lock")
}

// cleanup removes the lock file
func (sis *SingleInstanceService) cleanup() {
	if err := os.Remove(sis.lockFile); err != nil && !os.IsNotExist(err) {
		sis.logger.Error("Failed to remove lock file", err)
	}
}
