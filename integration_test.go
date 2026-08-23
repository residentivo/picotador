package integration

import (
	"context"
	"testing"
	"time"

	"github.com/residentivo/picotador/internal/config"
	"github.com/residentivo/picotador/internal/database"
	"github.com/residentivo/picotador/internal/fetcher"
	"github.com/residentivo/picotador/internal/logger"
	"github.com/residentivo/picotador/internal/scheduler"
)

// TestIntegration tests the integration between components
func TestIntegration(t *testing.T) {
	// This test requires a running PostgreSQL database
	// Skip if no database is available
	db, err := database.New("postgres://picotador:picotador_password@localhost:5432/picotador?sslmode=disable")
	if err != nil {
		t.Skip("PostgreSQL not available, skipping integration test")
	}
	defer db.Close()
	
	ctx := context.Background()
	
	// Initialize schema
	if err := db.InitSchema(ctx); err != nil {
		t.Fatalf("Failed to init schema: %v", err)
	}
	
	// Test config loading
	cfg, err := config.Load("configs/config.yaml.example")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	
	// Test logger
	logCfg := &logger.Config{
		Level:      cfg.Logger.Level,
		FilePath:   "",
		MaxSizeMB:  cfg.Logger.MaxSizeMB,
		MaxBackups: cfg.Logger.MaxBackups,
	}
	log := logger.New(logCfg, db, "test")
	
	// Test database operations
	ch := &database.Channel{
		ChannelID:       "UCtest123",
		Title:           "Test Channel",
		Description:     "Test Description",
		PlaylistID:      "PLtest123",
		ShortsPlaylistID: "PLshorts123",
		Active:          true,
	}
	
	if err := db.CreateChannel(ctx, ch); err != nil {
		t.Fatalf("Failed to create channel: %v", err)
	}
	
	// Test video creation
	v := &database.Video{
		ChannelID:     ch.ID,
		VideoID:       "dQw4w9WgXcQ",
		Title:         "Test Video",
		Description:   "Test Description",
		PublishedAt:   time.Now(),
		Duration:      300,
		ThumbnailURL:  "https://example.com/thumb.jpg",
		ViewCount:     1000,
		LikeCount:     100,
		ShortsGenerated: false,
	}
	
	if err := db.CreateVideo(ctx, v); err != nil {
		t.Fatalf("Failed to create video: %v", err)
	}
	
	// Test video exists check
	exists, err := db.VideoExists(ctx, ch.ID, "dQw4w9WgXcQ")
	if err != nil {
		t.Fatalf("Failed to check video existence: %v", err)
	}
	if !exists {
		t.Errorf("Video should exist")
	}
	
	// Test duplicate video (should not error)
	v2 := &database.Video{
		ChannelID:     ch.ID,
		VideoID:       "dQw4w9WgXcQ",
		Title:         "Test Video 2",
		Description:   "Test Description 2",
		PublishedAt:   time.Now(),
		Duration:      300,
		ThumbnailURL:  "https://example.com/thumb.jpg",
		ViewCount:     1000,
		LikeCount:     100,
		ShortsGenerated: false,
	}
	
	if err := db.CreateVideo(ctx, v2); err != nil {
		t.Fatalf("Failed to create duplicate video (should be no-op): %v", err)
	}
	
	// Test getting videos without shorts
	videos, err := db.GetVideosWithoutShorts(ctx, 10)
	if err != nil {
		t.Fatalf("Failed to get videos without shorts: %v", err)
	}
	if len(videos) == 0 {
		t.Errorf("Expected at least 1 video without shorts")
	}
	
	// Test logging
	if err := log.Info("Integration test completed"); err != nil {
		t.Fatalf("Failed to log: %v", err)
	}
	
	// Test scheduler
	sched := scheduler.New(log)
	status := sched.GetStatus()
	if status.Running {
		t.Errorf("Scheduler should not be running initially")
	}
	
	log.Info("All integration tests passed")
}