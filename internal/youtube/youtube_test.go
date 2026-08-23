package youtube

import (
	"testing"
	"time"
)

func TestChannel(t *testing.T) {
	ch := &Channel{
		ID:               "UC123",
		Title:            "Test Channel",
		Description:      "Test Description",
		PlaylistID:       "PL123",
		ShortsPlaylistID: "PL456",
	}
	
	if ch.ID != "UC123" {
		t.Errorf("ID = %s, want UC123", ch.ID)
	}
	if ch.Title != "Test Channel" {
		t.Errorf("Title = %s, want Test Channel", ch.Title)
	}
	if ch.PlaylistID != "PL123" {
		t.Errorf("PlaylistID = %s, want PL123", ch.PlaylistID)
	}
	if ch.ShortsPlaylistID != "PL456" {
		t.Errorf("ShortsPlaylistID = %s, want PL456", ch.ShortsPlaylistID)
	}
}

func TestVideo(t *testing.T) {
	now := time.Now()
	v := &Video{
		ID:           "dQw4w9WgXcQ",
		Title:        "Test Video",
		Description:  "Test Description",
		PublishedAt:  now,
		Duration:     300,
		ThumbnailURL: "https://example.com/thumb.jpg",
		ViewCount:    1000,
		LikeCount:    100,
	}
	
	if v.ID != "dQw4w9WgXcQ" {
		t.Errorf("ID = %s, want dQw4w9WgXcQ", v.ID)
	}
	if v.Duration != 300 {
		t.Errorf("Duration = %d, want 300", v.Duration)
	}
	if v.ViewCount != 1000 {
		t.Errorf("ViewCount = %d, want 1000", v.ViewCount)
	}
	if v.LikeCount != 100 {
		t.Errorf("LikeCount = %d, want 100", v.LikeCount)
	}
}

func TestPlaylistItem(t *testing.T) {
	item := &PlaylistItem{
		VideoID:    "dQw4w9WgXcQ",
		Title:      "Test Video",
		Position:   1,
		PlaylistID: "PL123",
	}
	
	if item.VideoID != "dQw4w9WgXcQ" {
		t.Errorf("VideoID = %s, want dQw4w9WgXcQ", item.VideoID)
	}
	if item.Position != 1 {
		t.Errorf("Position = %d, want 1", item.Position)
	}
	if item.PlaylistID != "PL123" {
		t.Errorf("PlaylistID = %s, want PL123", item.PlaylistID)
	}
}