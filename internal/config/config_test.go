package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	
	configContent := `
database:
  host: "localhost"
  port: 5432
  user: "test"
  password: "testpass"
  name: "testdb"
  sslmode: "disable"

google:
  client_id: "test_client_id"
  client_secret: "test_client_secret"
  redirect_url: "http://localhost:8080/callback"
  token_file: "token.json"

youtube:
  api_key: "test_api_key"
  channel_ids: "UC123,UC456"
  playlist_prefix: "cortes "

downloader:
  yt_dlp_path: "yt-dlp"
  output_dir: "./downloads"
  quality: "best"

cutter:
  ffmpeg_path: "ffmpeg"
  short_duration: 15
  output_dir: "./shorts"

uploader:
  upload_delay: 30
  max_retries: 3

scheduler:
  fetch_interval_hours: 1
  process_interval_hours: 1

control:
  port: 8080
  verbose_logging: false

logger:
  level: "info"
  file_path: "./logs/app.log"
  max_size_mb: 100
  max_backups: 5
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}
	
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	
	// Test database config
	if cfg.Database.Host != "localhost" {
		t.Errorf("Expected host=localhost, got %s", cfg.Database.Host)
	}
	if cfg.Database.Port != 5432 {
		t.Errorf("Expected port=5432, got %d", cfg.Database.Port)
	}
	if cfg.Database.User != "test" {
		t.Errorf("Expected user=test, got %s", cfg.Database.User)
	}
	if cfg.Database.Password != "testpass" {
		t.Errorf("Expected password=testpass, got %s", cfg.Database.Password)
	}
	if cfg.Database.Name != "testdb" {
		t.Errorf("Expected name=testdb, got %s", cfg.Database.Name)
	}
	
	// Test google config
	if cfg.Google.ClientID != "test_client_id" {
		t.Errorf("Expected client_id=test_client_id, got %s", cfg.Google.ClientID)
	}
	if cfg.Google.ClientSecret != "test_client_secret" {
		t.Errorf("Expected client_secret=test_client_secret, got %s", cfg.Google.ClientSecret)
	}
	
	// Test youtube config
	if cfg.YouTube.APIKey != "test_api_key" {
		t.Errorf("Expected api_key=test_api_key, got %s", cfg.YouTube.APIKey)
	}
	if cfg.YouTube.ChannelIDs != "UC123,UC456" {
		t.Errorf("Expected channel_ids=UC123,UC456, got %s", cfg.YouTube.ChannelIDs)
	}
	if cfg.YouTube.PlaylistPrefix != "cortes " {
		t.Errorf("Expected playlist_prefix='cortes ', got %s", cfg.YouTube.PlaylistPrefix)
	}
	
	// Test defaults
	if cfg.Downloader.YtDlpPath != "yt-dlp" {
		t.Errorf("Expected default yt_dlp_path=yt-dlp, got %s", cfg.Downloader.YtDlpPath)
	}
	if cfg.Cutter.ShortDuration != 15 {
		t.Errorf("Expected default short_duration=15, got %d", cfg.Cutter.ShortDuration)
	}
	if cfg.Scheduler.FetchIntervalHours != 1 {
		t.Errorf("Expected default fetch_interval_hours=1, got %d", cfg.Scheduler.FetchIntervalHours)
	}
	if cfg.Control.Port != 8080 {
		t.Errorf("Expected default port=8080, got %d", cfg.Control.Port)
	}
}

func TestLoadConfigWithDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	
	// Minimal config
	configContent := `
database:
  host: "localhost"
  user: "test"
  password: "test"
  name: "test"
`
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}
	
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}
	
	// Check defaults were applied
	if cfg.Database.Port != 5432 {
		t.Errorf("Expected default port=5432, got %d", cfg.Database.Port)
	}
	if cfg.Database.SSLMode != "disable" {
		t.Errorf("Expected default sslmode=disable, got %s", cfg.Database.SSLMode)
	}
	if cfg.Cutter.FFmpegPath != "ffmpeg" {
		t.Errorf("Expected default ffmpeg_path=ffmpeg, got %s", cfg.Cutter.FFmpegPath)
	}
	if cfg.Cutter.ShortDuration != 15 {
		t.Errorf("Expected default short_duration=15, got %d", cfg.Cutter.ShortDuration)
	}
	if cfg.Uploader.UploadDelay != 30 {
		t.Errorf("Expected default upload_delay=30, got %d", cfg.Uploader.UploadDelay)
	}
	if cfg.Uploader.MaxRetries != 3 {
		t.Errorf("Expected default max_retries=3, got %d", cfg.Uploader.MaxRetries)
	}
	if cfg.Scheduler.FetchIntervalHours != 1 {
		t.Errorf("Expected default fetch_interval_hours=1, got %d", cfg.Scheduler.FetchIntervalHours)
	}
	if cfg.Scheduler.ProcessIntervalHours != 1 {
		t.Errorf("Expected default process_interval_hours=1, got %d", cfg.Scheduler.ProcessIntervalHours)
	}
	if cfg.Control.Port != 8080 {
		t.Errorf("Expected default port=8080, got %d", cfg.Control.Port)
	}
	if cfg.Logger.Level != "info" {
		t.Errorf("Expected default level=info, got %s", cfg.Logger.Level)
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := &DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "test",
		Password: "pass",
		Name:     "testdb",
		SSLMode:  "disable",
	}
	
	dsn := cfg.DSN()
	expected := "postgres://test:pass@localhost:5432/testdb?sslmode=disable"
	if dsn != expected {
		t.Errorf("DSN() = %s, want %s", dsn, expected)
	}
}

func TestParseChannelIDs(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"UC123,UC456", []string{"UC123", "UC456"}},
		{"UC123, UC456", []string{"UC123", "UC456"}},
		{"UC123", []string{"UC123"}},
		{"", []string{}},
		{"  UC123  ,  UC456  ", []string{"UC123", "UC456"}},
	}
	
	for _, tt := range tests {
		result := ParseChannelIDs(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("ParseChannelIDs(%q) = %v, want %v", tt.input, result, tt.expected)
			continue
		}
		for i := range result {
			if result[i] != tt.expected[i] {
				t.Errorf("ParseChannelIDs(%q)[%d] = %q, want %q", tt.input, i, result[i], tt.expected[i])
			}
		}
	}
}