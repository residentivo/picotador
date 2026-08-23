package uploader

import (
	"testing"
)

func TestUploadResult(t *testing.T) {
	result := &UploadResult{
		ShortID:     "short-123",
		VideoID:     "dQw4w9WgXcQ",
		VideoFile:   "/tmp/shorts/dQw4w9WgXcQ_part001.mp4",
		YouTubeID:   "short_abc123",
		PlaylistID:  "PLshorts123",
		Title:       "Test Short",
		Description: "Test Description",
		Error:       nil,
		Attempts:    1,
	}
	
	if result.ShortID != "short-123" {
		t.Errorf("ShortID = %s, want short-123", result.ShortID)
	}
	if result.YouTubeID != "short_abc123" {
		t.Errorf("YouTubeID = %s, want short_abc123", result.YouTubeID)
	}
	if result.Attempts != 1 {
		t.Errorf("Attempts = %d, want 1", result.Attempts)
	}
	if result.Error != nil {
		t.Errorf("Error = %v, want nil", result.Error)
	}
}

func TestConfig(t *testing.T) {
	cfg := &Config{
		UploadDelay: 30,
		MaxRetries:  3,
	}
	
	if cfg.UploadDelay != 30 {
		t.Errorf("UploadDelay = %d, want 30", cfg.UploadDelay)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}
}

func TestShortUpload(t *testing.T) {
	su := &ShortUpload{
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
	if su.PlaylistID != "PLshorts123" {
		t.Errorf("PlaylistID = %s, want PLshorts123", su.PlaylistID)
	}
}