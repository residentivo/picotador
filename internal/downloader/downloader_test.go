package downloader

import (
	"testing"
)

func TestDownloadResult(t *testing.T) {
	result := &DownloadResult{
		VideoID:  "dQw4w9WgXcQ",
		FilePath: "/tmp/dQw4w9WgXcQ.mp4",
		Title:    "Test Video",
		Duration: 300,
		Error:    nil,
	}
	
	if result.VideoID != "dQw4w9WgXcQ" {
		t.Errorf("VideoID = %s, want dQw4w9WgXcQ", result.VideoID)
	}
	if result.Duration != 300 {
		t.Errorf("Duration = %d, want 300", result.Duration)
	}
	if result.Error != nil {
		t.Errorf("Error = %v, want nil", result.Error)
	}
}

func TestVideoInfo(t *testing.T) {
	info := &VideoInfo{
		ID:       "dQw4w9WgXcQ",
		Title:    "Test Video",
		Duration: 300,
	}
	
	if info.ID != "dQw4w9WgXcQ" {
		t.Errorf("ID = %s, want dQw4w9WgXcQ", info.ID)
	}
	if info.Title != "Test Video" {
		t.Errorf("Title = %s, want Test Video", info.Title)
	}
	if info.Duration != 300 {
		t.Errorf("Duration = %d, want 300", info.Duration)
	}
}

func TestConfig(t *testing.T) {
	cfg := &Config{
		YtDlpPath: "yt-dlp",
		OutputDir: "./downloads",
		Quality:   "best[height<=720]",
	}
	
	if cfg.YtDlpPath != "yt-dlp" {
		t.Errorf("YtDlpPath = %s, want yt-dlp", cfg.YtDlpPath)
	}
	if cfg.OutputDir != "./downloads" {
		t.Errorf("OutputDir = %s, want ./downloads", cfg.OutputDir)
	}
	if cfg.Quality != "best[height<=720]" {
		t.Errorf("Quality = %s, want best[height<=720]", cfg.Quality)
	}
}