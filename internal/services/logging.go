package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	InfoLevel LogLevel = iota
	WarnLevel
	ErrorLevel
)

// LoggingService provides logging functionality
type LoggingService struct {
	logger   *log.Logger
	logFile  *os.File
	mu       sync.Mutex
	logLevel LogLevel
}

// NewLoggingService creates a new logging service
func NewLoggingService() (*LoggingService, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Use AppData on Windows, .local/share on Unix-like systems
	var logDir string
	if os.Getenv("APPDATA") != "" {
		logDir = filepath.Join(os.Getenv("APPDATA"), "VpnChanger")
	} else {
		logDir = filepath.Join(homeDir, ".local", "share", "vpn-changer")
	}

	// Create log directory if it doesn't exist
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}

	// Create log file with timestamp
	logFileName := fmt.Sprintf("vpn-changer_%s.log", time.Now().Format("2006-01-02"))
	logPath := filepath.Join(logDir, logFileName)

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	logger := log.New(logFile, "", log.LstdFlags|log.Lmicroseconds)

	service := &LoggingService{
		logger:   logger,
		logFile:  logFile,
		logLevel: InfoLevel,
	}

	service.Info("VPN Changer logging service started")
	return service, nil
}

// Close closes the logging service and log file
func (ls *LoggingService) Close() error {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if ls.logFile != nil {
		ls.Info("VPN Changer logging service stopped")
		return ls.logFile.Close()
	}
	return nil
}

// SetLogLevel sets the minimum log level
func (ls *LoggingService) SetLogLevel(level LogLevel) {
	ls.mu.Lock()
	defer ls.mu.Unlock()
	ls.logLevel = level
}

// Info logs an info message
func (ls *LoggingService) Info(message string) {
	ls.log(InfoLevel, "INFO", message, nil)
}

// Warn logs a warning message
func (ls *LoggingService) Warn(message string) {
	ls.log(WarnLevel, "WARN", message, nil)
}

// Error logs an error message with optional error
func (ls *LoggingService) Error(message string, err error) {
	ls.log(ErrorLevel, "ERROR", message, err)
}

// log is the internal logging method
func (ls *LoggingService) log(level LogLevel, levelStr, message string, err error) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if level < ls.logLevel {
		return
	}

	logMessage := fmt.Sprintf("[%s] %s", levelStr, message)
	if err != nil {
		logMessage = fmt.Sprintf("%s: %v", logMessage, err)
	}

	if ls.logger != nil {
		ls.logger.Println(logMessage)
	}

	// Also output to console for development
	fmt.Printf("%s %s\n", time.Now().Format("2006-01-02 15:04:05.000"), logMessage)
}
