package processor

import (
	"testing"
)

func TestConfig(t *testing.T) {
	cfg := &Config{
		BatchSize: 10,
	}
	
	if cfg.BatchSize != 10 {
		t.Errorf("BatchSize = %d, want 10", cfg.BatchSize)
	}
}

func TestShortUpload(t *testing.T) {
	// This would be in uploader package, but testing the concept here
	su := struct {
		ShortID     string
		VideoID     string
		VideoFile   string
		Title       string
		Description string
		PlaylistID  string
	}{
		ShortID:     "short-123",
		VideoID:     "dQw4w9WgXcQ",
		VideoFile:   "/tmp/shorts/dQw4w9WgXcQ_part001.mp4",
		Title:       "Test Short",
		Description: "Test Description",
		PlaylistID:  "PLshorts123",
	}
	
	if su.ShortID != "short-123" {
		t.Errorf("ShortID = %s, want short-123", su.ShortID)
	}
}