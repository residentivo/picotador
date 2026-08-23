package logger

import (
	"testing"
)

func TestConfig(t *testing.T) {
	cfg := &Config{
		Level:      "debug",
		FilePath:   "./logs/test.log",
		MaxSizeMB:  50,
		MaxBackups: 3,
	}
	
	if cfg.Level != "debug" {
		t.Errorf("Level = %s, want debug", cfg.Level)
	}
	if cfg.FilePath != "./logs/test.log" {
		t.Errorf("FilePath = %s, want ./logs/test.log", cfg.FilePath)
	}
	if cfg.MaxSizeMB != 50 {
		t.Errorf("MaxSizeMB = %d, want 50", cfg.MaxSizeMB)
	}
	if cfg.MaxBackups != 3 {
		t.Errorf("MaxBackups = %d, want 3", cfg.MaxBackups)
	}
}

func TestLogEntry(t *testing.T) {
	entry := LogEntry{
		Level:     "info",
		Message:   "Test message",
		Component: "test",
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"key": "value"},
	}
	
	if entry.Level != "info" {
		t.Errorf("Level = %s, want info", entry.Level)
	}
	if entry.Message != "Test message" {
		t.Errorf("Message = %s, want Test message", entry.Message)
	}
	if entry.Component != "test" {
		t.Errorf("Component = %s, want test", entry.Component)
	}
	if entry.Metadata == nil {
		t.Errorf("Metadata = nil, want not nil")
	}
}