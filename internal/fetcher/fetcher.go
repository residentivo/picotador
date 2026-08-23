package fetcher

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/residentivo/picotador/internal/database"
	"github.com/residentivo/picotador/internal/logger"
	"github.com/residentivo/picotador/internal/youtube"
)

// Fetcher fetches videos from YouTube channels
type Fetcher struct {
	db         *database.DB
	youtube    *youtube.Client
	logger     *logger.Logger
	config     *Config
	control    ControlInterface
}

// Config holds fetcher configuration
type Config struct {
	ChannelIDs    string
	PlaylistPrefix string
}

// ControlInterface defines the control interface for process management
type ControlInterface interface {
	ShouldStop(processName string) (bool, string)
	IncrementStats(processName string, processed, failed int)
}

// New creates a new fetcher
func New(db *database.DB, ytClient *youtube.Client, log *logger.Logger, cfg *Config, control ControlInterface) *Fetcher {
	return &Fetcher{
		db:      db,
		youtube: ytClient,
		logger:  log.WithComponent("fetcher"),
		config:  cfg,
		control: control,
	}
}

// Name returns the fetcher name
func (f *Fetcher) Name() string {
	return "fetcher"
}

// FetchAllChannels fetches videos from all active channels
func (f *Fetcher) FetchAllChannels(ctx context.Context) error {
	f.logger.Info("starting fetch for all channels")
	
	channels, err := f.db.GetActiveChannels(ctx)
	if err != nil {
		return fmt.Errorf("get active channels: %w", err)
	}
	
	f.logger.Info("found active channels", "count", len(channels))
	
	totalProcessed := 0
	totalFailed := 0
	
	for _, ch := range channels {
		// Check if we should stop
		if f.control != nil {
			shouldStop, mode := f.control.ShouldStop("fetcher")
			if shouldStop {
				f.logger.Info("fetcher stop requested", "mode", mode)
				if mode == "immediate" {
					return fmt.Errorf("fetcher stopped: %s", mode)
				}
				// drain mode - finish current channel
			}
		}
		
		f.logger.Info("fetching videos for channel", "channel_id", ch.ChannelID, "title", ch.Title)
		
		processed, failed, err := f.fetchChannelVideos(ctx, ch)
		totalProcessed += processed
		totalFailed += failed
		
		if err != nil {
			f.logger.Error("failed to fetch channel videos", "channel_id", ch.ChannelID, "error", err)
			// Continue with other channels
		}
		
		// Update last fetched time
		if err := f.db.UpdateChannelLastFetched(ctx, ch.ChannelID); err != nil {
			f.logger.Warn("failed to update last fetched time", "channel_id", ch.ChannelID, "error", err)
		}
		
		// Increment stats
		if f.control != nil {
			f.control.IncrementStats("fetcher", processed, failed)
		}
	}
	
	f.logger.Info("fetch all channels completed", "processed", totalProcessed, "failed", totalFailed)
	return nil
}

// fetchChannelVideos fetches videos for a single channel
func (f *Fetcher) fetchChannelVideos(ctx context.Context, ch *database.Channel) (int, int, error) {
	// Get channel info from YouTube to get uploads playlist ID
	ytChannel, err := f.youtube.GetChannel(ctx, ch.ChannelID)
	if err != nil {
		return 0, 0, fmt.Errorf("get youtube channel: %w", err)
	}
	
	playlistID := ytChannel.PlaylistID
	if playlistID == "" {
		return 0, 0, fmt.Errorf("no uploads playlist for channel %s", ch.ChannelID)
	}
	
	// Update channel playlist ID if changed
	if ch.PlaylistID != playlistID {
		if err := f.db.UpdateChannelPlaylists(ctx, ch.ChannelID, playlistID, ch.ShortsPlaylistID); err != nil {
			f.logger.Warn("failed to update playlist ID", "channel_id", ch.ChannelID, "error", err)
		}
	}
	
	// Find or create shorts playlist
	shortsPlaylistID := ch.ShortsPlaylistID
	if shortsPlaylistID == "" {
		shortsPlaylistID, err = f.youtube.FindOrCreateShortsPlaylist(ctx, ch.Title, f.config.PlaylistPrefix)
		if err != nil {
			f.logger.Error("failed to find/create shorts playlist", "channel_id", ch.ChannelID, "error", err)
		} else {
			if err := f.db.UpdateChannelPlaylists(ctx, ch.ChannelID, playlistID, shortsPlaylistID); err != nil {
				f.logger.Warn("failed to update shorts playlist ID", "channel_id", ch.ChannelID, "error", err)
			}
		}
	}
	
	// Fetch videos from playlist
	videos, err := f.youtube.GetChannelVideos(ctx, playlistID, 50)
	if err != nil {
		return 0, 0, fmt.Errorf("get channel videos: %w", err)
	}
	
	f.logger.Info("found videos in channel", "channel_id", ch.ChannelID, "count", len(videos))
	
	processed := 0
	failed := 0
	
	for _, video := range videos {
		// Check if video already exists
		exists, err := f.db.VideoExists(ctx, ch.ID, video.ID)
		if err != nil {
			f.logger.Error("failed to check video existence", "video_id", video.ID, "error", err)
			failed++
			continue
		}
		
		if exists {
			f.logger.Verbose("video already exists, skipping", "video_id", video.ID)
			continue
		}
		
		// Create video record
		dbVideo := &database.Video{
			ChannelID:     ch.ID,
			VideoID:       video.ID,
			Title:         video.Title,
			Description:   video.Description,
			PublishedAt:   video.PublishedAt,
			Duration:      video.Duration,
			ThumbnailURL:  video.ThumbnailURL,
			ViewCount:     video.ViewCount,
			LikeCount:     video.LikeCount,
			ShortsGenerated: false,
		}
		
		if err := f.db.CreateVideo(ctx, dbVideo); err != nil {
			f.logger.Error("failed to create video record", "video_id", video.ID, "error", err)
			failed++
			continue
		}
		
		f.logger.Info("new video added", "video_id", video.ID, "title", video.Title)
		processed++
	}
	
	return processed, failed, nil
}

// ParseChannelIDs parses comma-separated channel IDs
func ParseChannelIDs(channelIDs string) []string {
	if channelIDs == "" {
		return []string{}
	}
	
	var ids []string
	for _, id := range strings.Split(channelIDs, ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}