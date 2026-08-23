package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/residentivo/picotador/internal/cutter"
	"github.com/residentivo/picotador/internal/database"
	"github.com/residentivo/picotador/internal/downloader"
	"github.com/residentivo/picotador/internal/logger"
	"github.com/residentivo/picotador/internal/uploader"
	"github.com/residentivo/picotador/internal/youtube"
)

// Processor processes videos to create and upload shorts
type Processor struct {
	db         *database.DB
	youtube    *youtube.Client
	downloader *downloader.Downloader
	cutter     *cutter.Cutter
	uploader   *uploader.Uploader
	logger     *logger.Logger
	config     *Config
	control    ControlInterface
}

// Config holds processor configuration
type Config struct {
	BatchSize int
}

// ControlInterface defines the control interface for process management
type ControlInterface interface {
	ShouldStop(processName string) (bool, string)
	IncrementStats(processName string, processed, failed int)
}

// New creates a new processor
func New(db *database.DB, ytClient *youtube.Client, dl *downloader.Downloader, ct *cutter.Cutter, up *uploader.Uploader, log *logger.Logger, cfg *Config, control ControlInterface) *Processor {
	return &Processor{
		db:         db,
		youtube:    ytClient,
		downloader: dl,
		cutter:     ct,
		uploader:   up,
		logger:     log.WithComponent("processor"),
		config:     cfg,
		control:    control,
	}
}

// Name returns the processor name
func (p *Processor) Name() string {
	return "processor"
}

// ProcessPendingShorts processes videos that don't have shorts generated yet
func (p *Processor) ProcessPendingShorts(ctx context.Context) error {
	p.logger.Info("starting shorts processing")
	
	batchSize := p.config.BatchSize
	if batchSize <= 0 {
		batchSize = 10
	}
	
	// Get videos without shorts
	videos, err := p.db.GetVideosWithoutShorts(ctx, batchSize)
	if err != nil {
		return fmt.Errorf("get videos without shorts: %w", err)
	}
	
	p.logger.Info("found videos to process", "count", len(videos))
	
	totalProcessed := 0
	totalFailed := 0
	
	for _, video := range videos {
		// Check if we should stop
		if p.control != nil {
			shouldStop, mode := p.control.ShouldStop("processor")
			if shouldStop {
				p.logger.Info("processor stop requested", "mode", mode)
				if mode == "immediate" {
					return fmt.Errorf("processor stopped: %s", mode)
				}
				// drain mode - finish current video
			}
		}
		
		p.logger.Info("processing video", "video_id", video.VideoID, "title", video.Title)
		
		processed, failed, err := p.processVideo(ctx, video)
		totalProcessed += processed
		totalFailed += failed
		
		if err != nil {
			p.logger.Error("failed to process video", "video_id", video.VideoID, "error", err)
			// Continue with other videos
		}
		
		// Increment stats
		if p.control != nil {
			p.control.IncrementStats("processor", processed, failed)
		}
	}
	
	p.logger.Info("shorts processing completed", "processed", totalProcessed, "failed", totalFailed)
	return nil
}

// processVideo processes a single video: download, cut, upload
func (p *Processor) processVideo(ctx context.Context, video *database.Video) (int, int, error) {
	processed := 0
	failed := 0
	
	// Step 1: Download video
	dlResult, err := p.downloader.DownloadVideo(ctx, video.VideoID)
	if err != nil {
		p.logger.Error("download failed", "video_id", video.VideoID, "error", err)
		failed++
		return processed, failed, err
	}
	
	// Update downloaded_at
	if err := p.db.UpdateVideoDownloaded(ctx, video.ID); err != nil {
		p.logger.Warn("failed to update downloaded_at", "video_id", video.VideoID, "error", err)
	}
	
	// Get video duration if not set
	duration := video.Duration
	if duration <= 0 && dlResult.Duration > 0 {
		duration = dlResult.Duration
	} else if duration <= 0 {
		// Try to get duration from file
		duration, _ = p.downloader.GetVideoDuration(dlResult.FilePath)
	}
	
	if duration <= 0 {
		p.logger.Warn("could not determine video duration, using default", "video_id", video.VideoID)
		duration = 300 // 5 minutes default
	}
	
	// Step 2: Cut video into shorts
	cutResults, err := p.cutter.CutVideo(ctx, video.VideoID, dlResult.FilePath, duration)
	if err != nil {
		p.logger.Error("cutting failed", "video_id", video.VideoID, "error", err)
		p.downloader.Cleanup(video.VideoID)
		failed++
		return processed, failed, err
	}
	
	// Step 3: Create short records and upload
	channel, err := p.getChannelForVideo(ctx, video.ChannelID)
	if err != nil {
		p.logger.Error("failed to get channel", "channel_id", video.ChannelID, "error", err)
	}
	
	shortsPlaylistID := ""
	if channel != nil {
		shortsPlaylistID = channel.ShortsPlaylistID
	}
	
	for _, cutResult := range cutResults {
		if cutResult.Error != nil {
			failed++
			continue
		}
		
		// Create short record in database
		short := &database.Short{
			VideoID:     video.ID,
			StartTime:   cutResult.StartTime,
			EndTime:     cutResult.EndTime,
			Title:       cutResult.Title,
			Description: cutResult.Description,
			Status:      "pending",
		}
		
		if err := p.db.CreateShort(ctx, short); err != nil {
			p.logger.Error("failed to create short record", "video_id", video.VideoID, "error", err)
			failed++
			continue
		}
		
		// Upload short
		uploadResult, err := p.uploader.UploadShort(ctx, short.ID, video.VideoID, cutResult.OutputPath, cutResult.Title, cutResult.Description, shortsPlaylistID)
		if err != nil {
			p.logger.Error("upload failed", "short_id", short.ID, "error", err)
			p.db.UpdateShortStatus(ctx, short.ID, "failed", "", err.Error())
			failed++
			continue
		}
		
		// Update short status
		if err := p.db.UpdateShortStatus(ctx, short.ID, "uploaded", uploadResult.YouTubeID, ""); err != nil {
			p.logger.Warn("failed to update short status", "short_id", short.ID, "error", err)
		}
		
		p.logger.Info("short uploaded", "short_id", short.ID, "youtube_id", uploadResult.YouTubeID)
		processed++
	}
	
	// Mark video as shorts generated
	if processed > 0 {
		if err := p.db.MarkVideoShortsGenerated(ctx, video.ID); err != nil {
			p.logger.Warn("failed to mark video as shorts generated", "video_id", video.VideoID, "error", err)
		}
	}
	
	// Cleanup downloaded files
	p.downloader.Cleanup(video.VideoID)
	p.cutter.Cleanup(video.VideoID)
	
	return processed, failed, nil
}

// getChannelForVideo gets the channel for a video
func (p *Processor) getChannelForVideo(ctx context.Context, channelID string) (*database.Channel, error) {
	return p.db.GetChannelByID(ctx, channelID)
}