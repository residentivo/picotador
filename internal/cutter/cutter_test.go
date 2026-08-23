package cutter

import (
	"testing"
)

func TestCutResult(t *testing.T) {
	result := &CutResult{
		VideoID:     "dQw4w9WgXcQ",
		InputPath:   "/tmp/dQw4w9WgXcQ.mp4",
		OutputPath:  "/tmp/shorts/dQw4w9WgXcQ_part001.mp4",
		StartTime:   0,
		EndTime:     15,
		Duration:    15,
		Title:       "Test Short Part 1",
		Description: "Test Description",
		Error:       nil,
	}
	
	if result.VideoID != "dQw4w9WgXcQ" {
		t.Errorf("VideoID = %s, want dQw4w9WgXcQ", result.VideoID)
	}
	if result.StartTime != 0 {
		t.Errorf("StartTime = %d, want 0", result.StartTime)
	}
	if result.EndTime != 15 {
		t.Errorf("EndTime = %d, want 15", result.EndTime)
	}
	if result.Duration != 15 {
		t.Errorf("Duration = %d, want 15", result.Duration)
	}
	if result.Error != nil {
		t.Errorf("Error = %v, want nil", result.Error)
	}
}

func TestConfig(t *testing.T) {
	cfg := &Config{
		FFmpegPath:    "ffmpeg",
		ShortDuration: 15,
		OutputDir:     "./shorts",
	}
	
	if cfg.FFmpegPath != "ffmpeg" {
		t.Errorf("FFmpegPath = %s, want ffmpeg", cfg.FFmpegPath)
	}
	if cfg.ShortDuration != 15 {
		t.Errorf("ShortDuration = %d, want 15", cfg.ShortDuration)
	}
	if cfg.OutputDir != "./shorts" {
		t.Errorf("OutputDir = %s, want ./shorts", cfg.OutputDir)
	}
}

func TestVideoInfo(t *testing.T) {
	info := &VideoInfo{
		Path:     "/tmp/video.mp4",
		Duration: 300.5,
		Width:    1920,
		Height:   1080,
		Codec:    "h264",
		Bitrate:  5000000,
	}
	
	if info.Duration != 300.5 {
		t.Errorf("Duration = %f, want 300.5", info.Duration)
	}
	if info.Width != 1920 {
		t.Errorf("Width = %d, want 1920", info.Width)
	}
	if info.Height != 1080 {
		t.Errorf("Height = %d, want 1080", info.Height)
	}
}