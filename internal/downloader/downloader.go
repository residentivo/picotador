package downloader

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/residentivo/picotador/internal/logger"
)

// Downloader handles video downloading using yt-dlp
type Downloader struct {
	config *Config
	logger *logger.Logger
}

// Config holds downloader configuration
type Config struct {
	YtDlpPath string
	OutputDir string
	Quality   string
}

// DownloadResult represents the result of a download
type DownloadResult struct {
	VideoID   string
	FilePath  string
	Title     string
	Duration  int
	Error     error
}

// New creates a new downloader
func New(cfg *Config, log *logger.Logger) *Downloader {
	return &Downloader{
		config: cfg,
		logger: log.WithComponent("downloader"),
	}
}

// DownloadVideo downloads a video by ID
func (d *Downloader) DownloadVideo(ctx context.Context, videoID string) (*DownloadResult, error) {
	d.logger.Info("starting download", "video_id", videoID)
	
	// Ensure output directory exists
	if err := os.MkdirAll(d.config.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	
	// Build output template
	outputTemplate := filepath.Join(d.config.OutputDir, "%(id)s.%(ext)s")
	
	// Build yt-dlp command
	args := []string{
		"-f", d.config.Quality,
		"-o", outputTemplate,
		"--no-playlist",
		"--write-info-json",
		"--write-thumbnail",
		"--convert-thumbnails", "jpg",
		"https://www.youtube.com/watch?v=" + videoID,
	}
	
	d.logger.Verbose("running yt-dlp", "args", strings.Join(args, " "))
	
	cmd := exec.CommandContext(ctx, d.config.YtDlpPath, args...)
	cmd.Dir = d.config.OutputDir
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		d.logger.Error("download failed", "video_id", videoID, "error", err, "output", string(output))
		return &DownloadResult{VideoID: videoID, Error: err}, err
	}
	
	// Find downloaded file
	filePath, err := d.findDownloadedFile(videoID)
	if err != nil {
		return nil, err
	}
	
	// Get video info from JSON
	info, err := d.getVideoInfo(videoID)
	if err != nil {
		d.logger.Warn("failed to get video info", "video_id", videoID, "error", err)
	}
	
	result := &DownloadResult{
		VideoID:  videoID,
		FilePath: filePath,
		Title:    info.Title,
		Duration: info.Duration,
	}
	
	d.logger.Info("download completed", "video_id", videoID, "file", filePath)
	return result, nil
}

// findDownloadedFile finds the downloaded video file
func (d *Downloader) findDownloadedFile(videoID string) (string, error) {
	extensions := []string{".mp4", ".mkv", ".webm", ".mov", ".avi"}
	
	for _, ext := range extensions {
		path := filepath.Join(d.config.OutputDir, videoID+ext)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	
	// Try glob pattern
	pattern := filepath.Join(d.config.OutputDir, videoID+".*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return "", err
	}
	
	for _, match := range matches {
		if !strings.HasSuffix(match, ".json") && !strings.HasSuffix(match, ".jpg") && !strings.HasSuffix(match, ".png") {
			return match, nil
		}
	}
	
	return "", fmt.Errorf("downloaded file not found for video %s", videoID)
}

// VideoInfo represents video metadata from yt-dlp
type VideoInfo struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
}

// getVideoInfo reads video info from the JSON file
func (d *Downloader) getVideoInfo(videoID string) (*VideoInfo, error) {
	jsonPath := filepath.Join(d.config.OutputDir, videoID+".info.json")
	
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, err
	}
	
	// Simple JSON parsing - in production use encoding/json
	var info VideoInfo
	// TODO: proper JSON unmarshal
	_ = data
	info.ID = videoID
	
	return &info, nil
}

// Cleanup removes downloaded files for a video
func (d *Downloader) Cleanup(videoID string) error {
	pattern := filepath.Join(d.config.OutputDir, videoID+".*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}
	
	for _, match := range matches {
		if err := os.Remove(match); err != nil {
			d.logger.Warn("failed to remove file", "file", match, "error", err)
		}
	}
	
	return nil
}

// CheckYtDlp checks if yt-dlp is available
func (d *Downloader) CheckYtDlp() error {
	cmd := exec.Command(d.config.YtDlpPath, "--version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("yt-dlp not found: %w", err)
	}
	return nil
}

// GetVideoDuration gets the duration of a video file using ffprobe
func (d *Downloader) GetVideoDuration(filePath string) (int, error) {
	cmd := exec.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", filePath)
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	
	var duration float64
	fmt.Sscanf(string(output), "%f", &duration)
	return int(duration), nil
}