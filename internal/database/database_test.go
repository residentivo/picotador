package database

import (
	"context"
	"testing"
	"time"
)

func TestChannel(t *testing.T) {
	ch := &Channel{
		ChannelID:       "UC123",
		Title:           "Test Channel",
		Description:     "Test Description",
		PlaylistID:      "PL123",
		ShortsPlaylistID: "PL456",
		Active:          true,
	}
	
	if ch.ChannelID != "UC123" {
		t.Errorf("ChannelID = %s, want UC123", ch.ChannelID)
	}
	if ch.Title != "Test Channel" {
		t.Errorf("Title = %s, want Test Channel", ch.Title)
	}
	if !ch.Active {
		t.Errorf("Active = false, want true")
	}
}

func TestVideo(t *testing.T) {
	now := time.Now()
	v := &Video{
		ChannelID:       "uuid-123",
		VideoID:         "dQw4w9WgXcQ",
		Title:           "Test Video",
		Description:     "Test Description",
		PublishedAt:     now,
		Duration:        300,
		ThumbnailURL:    "https://example.com/thumb.jpg",
		ViewCount:       1000,
		LikeCount:       100,
		ShortsGenerated: false,
	}
	
	if v.VideoID != "dQw4w9WgXcQ" {
		t.Errorf("VideoID = %s, want dQw4w9WgXcQ", v.VideoID)
	}
	if v.Duration != 300 {
		t.Errorf("Duration = %d, want 300", v.Duration)
	}
	if v.ShortsGenerated {
		t.Errorf("ShortsGenerated = true, want false")
	}
}

func TestShort(t *testing.T) {
	s := &Short{
		VideoID:      "uuid-123",
		ShortVideoID: "short_abc",
		StartTime:    0,
		EndTime:      15,
		Title:        "Test Short",
		Description:  "Test Description",
		Status:       "pending",
	}
	
	if s.StartTime != 0 {
		t.Errorf("StartTime = %d, want 0", s.StartTime)
	}
	if s.EndTime != 15 {
		t.Errorf("EndTime = %d, want 15", s.EndTime)
	}
	if s.Status != "pending" {
		t.Errorf("Status = %s, want pending", s.Status)
	}
}

func TestProcessControl(t *testing.T) {
	now := time.Now()
	pc := &ProcessControl{
		ProcessName:    "fetcher",
		Status:         "running",
		StopMode:       "immediate",
		LastRunAt:      &now,
		ItemsProcessed: 10,
		ItemsFailed:    2,
	}
	
	if pc.ProcessName != "fetcher" {
		t.Errorf("ProcessName = %s, want fetcher", pc.ProcessName)
	}
	if pc.Status != "running" {
		t.Errorf("Status = %s, want running", pc.Status)
	}
	if pc.ItemsProcessed != 10 {
		t.Errorf("ItemsProcessed = %d, want 10", pc.ItemsProcessed)
	}
	if pc.ItemsFailed != 2 {
		t.Errorf("ItemsFailed = %d, want 2", pc.ItemsFailed)
	}
}

func TestLogEntry(t *testing.T) {
	now := time.Now()
	le := &LogEntry{
		Level:     "info",
		Message:   "Test message",
		Component: "test",
		Metadata:  `{"key": "value"}`,
		CreatedAt: now,
	}
	
	if le.Level != "info" {
		t.Errorf("Level = %s, want info", le.Level)
	}
	if le.Message != "Test message" {
		t.Errorf("Message = %s, want Test message", le.Message)
	}
}