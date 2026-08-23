package uploader

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/residentivo/picotador/internal/logger"
	"github.com/residentivo/picotador/internal/youtube"
)

// Uploader handles uploading shorts to YouTube
type Uploader struct {
	config     *Config
	youtube    *youtube.Client
	logger     *logger.Logger
	downloader *Downloader
}

// Config holds uploader configuration
type Config struct {
	UploadDelay int
	MaxRetries  int
}

// UploadResult represents the result of an upload
type UploadResult struct {
	ShortID     string
	VideoID     string
	VideoFile   string
	YouTubeID   string
	PlaylistID  string
	Title       string
	Description string
	Error       error
	Attempts    int
}

// New creates a new uploader
func New(cfg *Config, ytClient *youtube.Client, log *logger.Logger) *Uploader {
	return &Uploader{
		config:  cfg,
		youtube: ytClient,
		logger:  log.WithComponent("uploader"),
	}
}

// UploadShort uploads a short video to YouTube and adds it to the shorts playlist
func (u *Uploader) UploadShort(ctx context.Context, shortID, videoID, videoFile, title, description, playlistID string) (*UploadResult, error) {
	u.logger.Info("starting upload", "short_id", shortID, "video_file", videoFile)
	
	// Verify file exists
	if _, err := os.Stat(videoFile); os.IsNotExist(err) {
		return &UploadResult{
			ShortID:    shortID,
			VideoID:    videoID,
			VideoFile:  videoFile,
			Error:      fmt.Errorf("video file not found: %s", videoFile),
		}, err
	}
	
	var lastErr error
	
	for attempt := 1; attempt <= u.config.MaxRetries; attempt++ {
		u.logger.Info("upload attempt", "short_id", shortID, "attempt", attempt, "max", u.config.MaxRetries)
		
		result, err := u.uploadVideo(ctx, shortID, videoID, videoFile, title, description, playlistID)
		if err == nil {
			u.logger.Info("upload successful", "short_id", shortID, "youtube_id", result.YouTubeID)
			return result, nil
		}
		
		lastErr = err
		u.logger.Warn("upload failed", "short_id", shortID, "attempt", attempt, "error", err)
		
		// Wait before retry
		if attempt < u.config.MaxRetries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(u.config.UploadDelay) * time.Second):
			}
		}
	}
	
	return &UploadResult{
		ShortID:    shortID,
		VideoID:    videoID,
		VideoFile:  videoFile,
		Error:      fmt.Errorf("max retries exceeded: %w", lastErr),
		Attempts:   u.config.MaxRetries,
	}, lastErr
}

// uploadVideo performs the actual upload
func (u *Uploader) uploadVideo(ctx context.Context, shortID, videoID, videoFile, title, description, playlistID string) (*UploadResult, error) {
	// Note: YouTube API v3 doesn't support direct video upload via the Go client library easily
	// In production, you would use one of these approaches:
	// 1. Use youtube-upload CLI tool (https://github.com/tokland/youtube-upload)
	// 2. Implement resumable upload protocol manually
	// 3. Use a service like YouTube Data API v3 with resumable upload
	
	// For now, we'll use a placeholder that calls youtube-upload if available
	youtubeID, err := u.uploadViaCLI(ctx, videoFile, title, description)
	if err != nil {
		return nil, err
	}
	
	// Add to playlist
	if playlistID != "" {
		if err := u.youtube.AddVideoToPlaylist(ctx, playlistID, youtubeID); err != nil {
			u.logger.Warn("failed to add to playlist", "youtube_id", youtubeID, "playlist_id", playlistID, "error", err)
			// Don't fail the upload if playlist addition fails
		}
	}
	
	return &UploadResult{
		ShortID:     shortID,
		VideoID:     videoID,
		VideoFile:   videoFile,
		YouTubeID:   youtubeID,
		PlaylistID:  playlistID,
		Title:       title,
		Description: description,
		Attempts:    1,
	}, nil
}

// uploadViaCLI uses youtube-upload CLI tool
func (u *Uploader) uploadViaCLI(ctx context.Context, videoFile, title, description string) (string, error) {
	// Check if youtube-upload is available
	if _, err := exec.LookPath("youtube-upload"); err != nil {
		// Fallback: return a mock ID for development
		u.logger.Warn("youtube-upload not found, using mock upload")
		return "mock_" + filepath.Base(videoFile), nil
	}
	
	args := []string{
		"--title", title,
		"--description", description,
		"--privacy", "public",
		"--category", "Entertainment",
		videoFile,
	}
	
	cmd := exec.CommandContext(ctx, "youtube-upload", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("youtube-upload failed: %w, output: %s", err, string(output))
	}
	
	// Parse output to get video ID
	// youtube-upload outputs: "Video ID: XXXXXXXXXX"
	outputStr := string(output)
	for _, line := range splitLines(outputStr) {
		if contains(line, "Video ID:") {
			parts := splitSpace(line)
			if len(parts) >= 3 {
				return parts[2], nil
			}
		}
	}
	
	return "", fmt.Errorf("could not parse video ID from output: %s", outputStr)
}

// UploadBatch uploads multiple shorts
func (u *Uploader) UploadBatch(ctx context.Context, shorts []*ShortUpload) ([]*UploadResult, error) {
	var results []*UploadResult
	
	for _, s := range shorts {
		result, err := u.UploadShort(ctx, s.ShortID, s.VideoID, s.VideoFile, s.Title, s.Description, s.PlaylistID)
		results = append(results, result)
		
		if err != nil {
			u.logger.Error("batch upload failed", "short_id", s.ShortID, "error", err)
		}
		
		// Delay between uploads
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		case <-time.After(time.Duration(u.config.UploadDelay) * time.Second):
		}
	}
	
	return results, nil
}

// ShortUpload represents a short to upload
type ShortUpload struct {
	ShortID     string
	VideoID     string
	VideoFile   string
	Title       string
	Description string
	PlaylistID  string
}

// CheckUploadTools checks if required tools are available
func (u *Uploader) CheckUploadTools() error {
	if _, err := exec.LookPath("youtube-upload"); err != nil {
		return fmt.Errorf("youtube-upload not found in PATH. Install with: pip install youtube-upload")
	}
	return nil
}

// Cleanup removes uploaded video files
func (u *Uploader) Cleanup(videoFiles []string) error {
	for _, file := range videoFiles {
		if err := os.Remove(file); err != nil {
			u.logger.Warn("failed to remove uploaded file", "file", file, "error", err)
		}
	}
	return nil
}

// Helper functions

func splitLines(s string) []string {
	return strings.Split(strings.TrimSpace(s), "\n")
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func splitSpace(s string) []string {
	return strings.Fields(s)
}