package cutter

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/residentivo/picotador/internal/logger"
)

// Cutter handles video cutting using ffmpeg
type Cutter struct {
	config *Config
	logger *logger.Logger
}

// Config holds cutter configuration
type Config struct {
	FFmpegPath    string
	ShortDuration int
	OutputDir     string
}

// CutResult represents the result of a cut operation
type CutResult struct {
	VideoID     string
	InputPath   string
	OutputPath  string
	StartTime   int
	EndTime     int
	Duration    int
	Title       string
	Description string
	Error       error
}

// New creates a new cutter
func New(cfg *Config, log *logger.Logger) *Cutter {
	return &Cutter{
		config: cfg,
		logger: log.WithComponent("cutter"),
	}
}

// CutVideo cuts a video into 15-second segments
func (c *Cutter) CutVideo(ctx context.Context, videoID, inputPath string, duration int) ([]*CutResult, error) {
	c.logger.Info("starting video cutting", "video_id", videoID, "input", inputPath, "duration", duration)
	
	// Ensure output directory exists
	if err := os.MkdirAll(c.config.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	
	shortDuration := c.config.ShortDuration
	if shortDuration <= 0 {
		shortDuration = 15
	}
	
	var results []*CutResult
	
	// Calculate number of segments
	numSegments := duration / shortDuration
	if duration%shortDuration > 0 {
		numSegments++
	}
	
	// Limit to reasonable number of segments (max 20 per video)
	if numSegments > 20 {
		numSegments = 20
	}
	
	for i := 0; i < numSegments; i++ {
		startTime := i * shortDuration
		endTime := startTime + shortDuration
		
		if endTime > duration {
			endTime = duration
		}
		
		segmentDuration := endTime - startTime
		
		// Skip very short segments (< 5 seconds)
		if segmentDuration < 5 {
			continue
		}
		
		outputFileName := fmt.Sprintf("%s_part%03d.mp4", videoID, i+1)
		outputPath := filepath.Join(c.config.OutputDir, outputFileName)
		
		result, err := c.cutSegment(ctx, videoID, inputPath, outputPath, startTime, segmentDuration, i+1, numSegments)
		if err != nil {
			c.logger.Error("failed to cut segment", "video_id", videoID, "segment", i+1, "error", err)
			result.Error = err
		}
		
		results = append(results, result)
		
		// Small delay between segments
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	
	c.logger.Info("video cutting completed", "video_id", videoID, "segments", len(results))
	return results, nil
}

// cutSegment cuts a single segment from the video
func (c *Cutter) cutSegment(ctx context.Context, videoID, inputPath, outputPath string, startTime, duration, partNum, totalParts int) (*CutResult, error) {
	// Use ffmpeg to cut the segment
	// -ss before -i for fast seeking, -t for duration
	args := []string{
		"-y", // overwrite output
		"-ss", strconv.Itoa(startTime),
		"-i", inputPath,
		"-t", strconv.Itoa(duration),
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "128k",
		"-movflags", "+faststart",
		"-vf", "scale=-2:1080:force_original_aspect_ratio=decrease,pad=1080:1080:(ow-iw)/2:(oh-ih)/2", // Vertical format for shorts
		outputPath,
	}
	
	c.logger.Verbose("running ffmpeg", "args", strings.Join(args, " "))
	
	cmd := exec.CommandContext(ctx, c.config.FFmpegPath, args...)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CutResult{
			VideoID:    videoID,
			InputPath:  inputPath,
			OutputPath: outputPath,
			StartTime:  startTime,
			EndTime:    startTime + duration,
			Duration:   duration,
			Error:      fmt.Errorf("ffmpeg failed: %w, output: %s", err, string(output)),
		}, err
	}
	
	// Verify output file exists and has content
	info, err := os.Stat(outputPath)
	if err != nil {
		return &CutResult{
			VideoID:    videoID,
			InputPath:  inputPath,
			OutputPath: outputPath,
			StartTime:  startTime,
			EndTime:    startTime + duration,
			Duration:   duration,
			Error:      fmt.Errorf("output file not created: %w", err),
		}, err
	}
	
	if info.Size() == 0 {
		os.Remove(outputPath)
		return &CutResult{
			VideoID:    videoID,
			InputPath:  inputPath,
			OutputPath: outputPath,
			StartTime:  startTime,
			EndTime:    startTime + duration,
			Duration:   duration,
			Error:      fmt.Errorf("output file is empty"),
		}, fmt.Errorf("output file is empty")
	}
	
	result := &CutResult{
		VideoID:    videoID,
		InputPath:  inputPath,
		OutputPath: outputPath,
		StartTime:  startTime,
		EndTime:    startTime + duration,
		Duration:   duration,
		Title:      fmt.Sprintf("%s - Parte %d/%d", videoID, partNum, totalParts),
		Description: fmt.Sprintf("Shorts gerado automaticamente do vídeo %s (parte %d de %d)", videoID, partNum, totalParts),
	}
	
	c.logger.Info("segment cut completed", "video_id", videoID, "part", partNum, "output", outputPath, "size", info.Size())
	return result, nil
}

// CheckFFmpeg checks if ffmpeg is available
func (c *Cutter) CheckFFmpeg() error {
	cmd := exec.Command(c.config.FFmpegPath, "-version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg not found: %w", err)
	}
	return nil
}

// GetVideoInfo gets video info using ffprobe
func (c *Cutter) GetVideoInfo(filePath string) (*VideoInfo, error) {
	cmd := exec.Command("ffprobe", "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", filePath)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	
	// TODO: parse JSON properly
	return &VideoInfo{
		Path: filePath,
	}, nil
}

// VideoInfo represents video metadata
type VideoInfo struct {
	Path      string
	Duration  float64
	Width     int
	Height    int
	Codec     string
	Bitrate   int64
}

// Cleanup removes cut segments for a video
func (c *Cutter) Cleanup(videoID string) error {
	pattern := filepath.Join(c.config.OutputDir, videoID+"_part*.mp4")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}
	
	for _, match := range matches {
		if err := os.Remove(match); err != nil {
			c.logger.Warn("failed to remove segment", "file", match, "error", err)
		}
	}
	
	return nil
}