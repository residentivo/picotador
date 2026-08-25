package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// DB wraps the database connection pool
type DB struct {
	Pool *sql.DB
}

// Channel represents a YouTube channel to monitor
type Channel struct {
	ID              string     `json:"id" db:"id"`
	ChannelID       string     `json:"channel_id" db:"channel_id"`
	Title           string     `json:"title" db:"title"`
	Description     string     `json:"description" db:"description"`
	PlaylistID      string     `json:"playlist_id" db:"playlist_id"`
	ShortsPlaylistID string    `json:"shorts_playlist_id" db:"shorts_playlist_id"`
	Active          bool       `json:"active" db:"active"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
	LastFetchedAt   *time.Time `json:"last_fetched_at" db:"last_fetched_at"`
}

// Video represents a YouTube video
type Video struct {
	ID            string     `json:"id" db:"id"`
	ChannelID     string     `json:"channel_id" db:"channel_id"`
	VideoID       string     `json:"video_id" db:"video_id"`
	Title         string     `json:"title" db:"title"`
	Description   string     `json:"description" db:"description"`
	PublishedAt   time.Time  `json:"published_at" db:"published_at"`
	Duration      int        `json:"duration" db:"duration"` // in seconds
	ThumbnailURL  string     `json:"thumbnail_url" db:"thumbnail_url"`
	ViewCount     int64      `json:"view_count" db:"view_count"`
	LikeCount     int64      `json:"like_count" db:"like_count"`
	ShortsGenerated bool     `json:"shorts_generated" db:"shorts_generated"`
	DownloadedAt  *time.Time `json:"downloaded_at" db:"downloaded_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// Short represents a generated short video
type Short struct {
	ID           string     `json:"id" db:"id"`
	VideoID      string     `json:"video_id" db:"video_id"`
	ShortVideoID string     `json:"short_video_id" db:"short_video_id"`
	StartTime    int        `json:"start_time" db:"start_time"` // in seconds
	EndTime      int        `json:"end_time" db:"end_time"`     // in seconds
	Title        string     `json:"title" db:"title"`
	Description  string     `json:"description" db:"description"`
	UploadedAt   *time.Time `json:"uploaded_at" db:"uploaded_at"`
	Status       string     `json:"status" db:"status"` // pending, uploading, uploaded, failed
	ErrorMessage string     `json:"error_message" db:"error_message"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// LogEntry represents a system log entry
type LogEntry struct {
	ID        string    `json:"id" db:"id"`
	Level     string    `json:"level" db:"level"`
	Message   string    `json:"message" db:"message"`
	Component string    `json:"component" db:"component"`
	Metadata  string    `json:"metadata" db:"metadata"` // JSON
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ProcessControl represents the state of background processes
type ProcessControl struct {
	ID              string     `json:"id" db:"id"`
	ProcessName     string     `json:"process_name" db:"process_name"` // fetcher, processor
	Status          string     `json:"status" db:"status"`             // running, stopped, stopping, draining
	StopMode        string     `json:"stop_mode" db:"stop_mode"`       // immediate, drain
	LastRunAt       *time.Time `json:"last_run_at" db:"last_run_at"`
	NextRunAt       *time.Time `json:"next_run_at" db:"next_run_at"`
	ItemsProcessed  int        `json:"items_processed" db:"items_processed"`
	ItemsFailed     int        `json:"items_failed" db:"items_failed"`
	ErrorMessage    string     `json:"error_message" db:"error_message"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// New creates a new database connection pool
func New(dsn string) (*DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(30 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return &DB{Pool: db}, nil
}

// Close closes the database connection pool
func (db *DB) Close() {
	db.Pool.Close()
}

// InitSchema creates the database schema
func (db *DB) InitSchema(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS channels (
			id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
			channel_id VARCHAR(255) UNIQUE NOT NULL,
			title VARCHAR(500),
			description TEXT,
			playlist_id VARCHAR(255),
			shorts_playlist_id VARCHAR(255),
			active BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			last_fetched_at TIMESTAMP NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		`CREATE TABLE IF NOT EXISTS videos (
			id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
			channel_id CHAR(36) NOT NULL,
			video_id VARCHAR(255) NOT NULL,
			title VARCHAR(1000),
			description TEXT,
			published_at TIMESTAMP NULL,
			duration INTEGER DEFAULT 0,
			thumbnail_url VARCHAR(1000),
			view_count BIGINT DEFAULT 0,
			like_count BIGINT DEFAULT 0,
			shorts_generated BOOLEAN DEFAULT false,
			downloaded_at TIMESTAMP NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			UNIQUE KEY unique_channel_video (channel_id, video_id),
			FOREIGN KEY (channel_id) REFERENCES channels(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		`CREATE INDEX IF NOT EXISTS idx_videos_channel_id ON videos(channel_id);`,
		`CREATE INDEX IF NOT EXISTS idx_videos_shorts_generated ON videos(shorts_generated);`,
		`CREATE INDEX IF NOT EXISTS idx_videos_published_at ON videos(published_at DESC);`,

		`CREATE TABLE IF NOT EXISTS shorts (
			id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
			video_id CHAR(36) NOT NULL,
			short_video_id VARCHAR(255),
			start_time INTEGER NOT NULL,
			end_time INTEGER NOT NULL,
			title VARCHAR(1000),
			description TEXT,
			uploaded_at TIMESTAMP NULL,
			status VARCHAR(50) DEFAULT 'pending',
			error_message TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			FOREIGN KEY (video_id) REFERENCES videos(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		`CREATE INDEX IF NOT EXISTS idx_shorts_video_id ON shorts(video_id);`,
		`CREATE INDEX IF NOT EXISTS idx_shorts_status ON shorts(status);`,

		`CREATE TABLE IF NOT EXISTS logs (
			id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
			level VARCHAR(20) NOT NULL,
			message TEXT NOT NULL,
			component VARCHAR(100),
			metadata JSON,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		`CREATE INDEX IF NOT EXISTS idx_logs_created_at ON logs(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_logs_level ON logs(level);`,

		`CREATE TABLE IF NOT EXISTS process_control (
			id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
			process_name VARCHAR(50) UNIQUE NOT NULL,
			status VARCHAR(20) DEFAULT 'stopped',
			stop_mode VARCHAR(20) DEFAULT 'immediate',
			last_run_at TIMESTAMP NULL,
			next_run_at TIMESTAMP NULL,
			items_processed INTEGER DEFAULT 0,
			items_failed INTEGER DEFAULT 0,
			error_message TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		`INSERT INTO process_control (process_name, status) VALUES 
			('fetcher', 'stopped'),
			('processor', 'stopped')
		ON DUPLICATE KEY UPDATE status = VALUES(status);`,
	}

	for _, query := range queries {
		if _, err := db.Pool.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("execute query: %w", err)
		}
	}

	return nil
}

// Channel operations

func (db *DB) CreateChannel(ctx context.Context, ch *Channel) error {
	query := `
		INSERT INTO channels (channel_id, title, description, playlist_id, shorts_playlist_id, active)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			description = VALUES(description),
			playlist_id = VALUES(playlist_id),
			shorts_playlist_id = VALUES(shorts_playlist_id),
			active = VALUES(active),
			updated_at = CURRENT_TIMESTAMP`

	result, err := db.Pool.ExecContext(ctx, query, ch.ChannelID, ch.Title, ch.Description,
		ch.PlaylistID, ch.ShortsPlaylistID, ch.Active)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	ch.ID = fmt.Sprintf("%d", id)
	
	// Get the created record
	return db.GetChannelByChannelID(ctx, ch.ChannelID, ch)
}

func (db *DB) GetChannelByChannelID(ctx context.Context, channelID string, ch *Channel) error {
	query := `SELECT id, channel_id, title, description, playlist_id, shorts_playlist_id, active, created_at, updated_at, last_fetched_at FROM channels WHERE channel_id = ?`
	return db.Pool.QueryRowContext(ctx, query, channelID).Scan(
		&ch.ID, &ch.ChannelID, &ch.Title, &ch.Description,
		&ch.PlaylistID, &ch.ShortsPlaylistID, &ch.Active, &ch.CreatedAt, &ch.UpdatedAt, &ch.LastFetchedAt)
}

func (db *DB) GetActiveChannels(ctx context.Context) ([]*Channel, error) {
	query := `SELECT id, channel_id, title, description, playlist_id, shorts_playlist_id, active, created_at, updated_at, last_fetched_at FROM channels WHERE active = true`
	rows, err := db.Pool.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []*Channel
	for rows.Next() {
		var ch Channel
		if err := rows.Scan(&ch.ID, &ch.ChannelID, &ch.Title, &ch.Description,
			&ch.PlaylistID, &ch.ShortsPlaylistID, &ch.Active, &ch.CreatedAt, &ch.UpdatedAt, &ch.LastFetchedAt); err != nil {
			return nil, err
		}
		channels = append(channels, &ch)
	}
	return channels, rows.Err()
}

func (db *DB) UpdateChannelLastFetched(ctx context.Context, channelID string) error {
	query := `UPDATE channels SET last_fetched_at = NOW(), updated_at = NOW() WHERE channel_id = ?`
	_, err := db.Pool.ExecContext(ctx, query, channelID)
	return err
}

func (db *DB) UpdateChannelPlaylists(ctx context.Context, channelID, playlistID, shortsPlaylistID string) error {
	query := `UPDATE channels SET playlist_id = ?, shorts_playlist_id = ?, updated_at = NOW() WHERE channel_id = ?`
	_, err := db.Pool.ExecContext(ctx, query, playlistID, shortsPlaylistID, channelID)
	return err
}

// Video operations

func (db *DB) CreateVideo(ctx context.Context, v *Video) error {
	query := `
		INSERT INTO videos (channel_id, video_id, title, description, published_at, duration, thumbnail_url, view_count, like_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			description = VALUES(description),
			published_at = VALUES(published_at),
			duration = VALUES(duration),
			thumbnail_url = VALUES(thumbnail_url),
			view_count = VALUES(view_count),
			like_count = VALUES(like_count),
			updated_at = CURRENT_TIMESTAMP`

	result, err := db.Pool.ExecContext(ctx, query, v.ChannelID, v.VideoID, v.Title, v.Description,
		v.PublishedAt, v.Duration, v.ThumbnailURL, v.ViewCount, v.LikeCount)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	v.ID = fmt.Sprintf("%d", id)
	return nil
}

func (db *DB) VideoExists(ctx context.Context, channelID, videoID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM videos WHERE channel_id = ? AND video_id = ?)`
	var exists bool
	err := db.Pool.QueryRowContext(ctx, query, channelID, videoID).Scan(&exists)
	return exists, err
}

func (db *DB) GetVideosWithoutShorts(ctx context.Context, limit int) ([]*Video, error) {
	query := `
		SELECT id, channel_id, video_id, title, description, published_at, duration, thumbnail_url, view_count, like_count, shorts_generated, downloaded_at, created_at, updated_at
		FROM videos
		WHERE shorts_generated = false
		ORDER BY published_at DESC
		LIMIT ?`

	rows, err := db.Pool.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var videos []*Video
	for rows.Next() {
		var v Video
		if err := rows.Scan(&v.ID, &v.ChannelID, &v.VideoID, &v.Title, &v.Description,
			&v.PublishedAt, &v.Duration, &v.ThumbnailURL, &v.ViewCount, &v.LikeCount,
			&v.ShortsGenerated, &v.DownloadedAt, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		videos = append(videos, &v)
	}
	return videos, rows.Err()
}

func (db *DB) MarkVideoShortsGenerated(ctx context.Context, videoID string) error {
	query := `UPDATE videos SET shorts_generated = true, updated_at = NOW() WHERE id = ?`
	_, err := db.Pool.ExecContext(ctx, query, videoID)
	return err
}

func (db *DB) UpdateVideoDownloaded(ctx context.Context, videoID string) error {
	query := `UPDATE videos SET downloaded_at = NOW(), updated_at = NOW() WHERE id = ?`
	_, err := db.Pool.ExecContext(ctx, query, videoID)
	return err
}

// Short operations

func (db *DB) CreateShort(ctx context.Context, s *Short) error {
	query := `
		INSERT INTO shorts (video_id, start_time, end_time, title, description, status)
		VALUES (?, ?, ?, ?, ?, ?)`

	result, err := db.Pool.ExecContext(ctx, query, s.VideoID, s.StartTime, s.EndTime, s.Title, s.Description, s.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	s.ID = fmt.Sprintf("%d", id)
	return nil
}

func (db *DB) GetPendingShorts(ctx context.Context, limit int) ([]*Short, error) {
	query := `
		SELECT id, video_id, short_video_id, start_time, end_time, title, description, uploaded_at, status, error_message, created_at, updated_at
		FROM shorts
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT ?`

	rows, err := db.Pool.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shorts []*Short
	for rows.Next() {
		var s Short
		if err := rows.Scan(&s.ID, &s.VideoID, &s.ShortVideoID, &s.StartTime, &s.EndTime,
			&s.Title, &s.Description, &s.UploadedAt, &s.Status, &s.ErrorMessage, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		shorts = append(shorts, &s)
	}
	return shorts, rows.Err()
}

func (db *DB) UpdateShortStatus(ctx context.Context, shortID, status, shortVideoID, errorMsg string) error {
	query := `UPDATE shorts SET status = ?, short_video_id = ?, error_message = ?, updated_at = NOW() WHERE id = ?`
	if status == "uploaded" {
		query = `UPDATE shorts SET status = ?, short_video_id = ?, error_message = ?, uploaded_at = NOW(), updated_at = NOW() WHERE id = ?`
	}
	_, err := db.Pool.ExecContext(ctx, query, status, shortVideoID, errorMsg, shortID)
	return err
}

// Log operations

func (db *DB) Log(ctx context.Context, level, message, component, metadata string) error {
	query := `INSERT INTO logs (level, message, component, metadata) VALUES (?, ?, ?, ?)`
	_, err := db.Pool.ExecContext(ctx, query, level, message, component, metadata)
	return err
}

func (db *DB) GetLogs(ctx context.Context, level string, limit, offset int) ([]*LogEntry, error) {
	query := `SELECT id, level, message, component, metadata, created_at FROM logs`
	args := []interface{}{}

	if level != "" {
		query += ` WHERE level = ?`
		args = append(args, level)
		query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
		args = append(args, limit, offset)
	} else {
		query += ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
		args = append(args, limit, offset)
	}

	rows, err := db.Pool.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*LogEntry
	for rows.Next() {
		var l LogEntry
		if err := rows.Scan(&l.ID, &l.Level, &l.Message, &l.Component, &l.Metadata, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, &l)
	}
	return logs, rows.Err()
}

// ProcessControl operations

func (db *DB) GetProcessControl(ctx context.Context, processName string) (*ProcessControl, error) {
	query := `SELECT id, process_name, status, stop_mode, last_run_at, next_run_at, items_processed, items_failed, error_message, created_at, updated_at FROM process_control WHERE process_name = ?`
	var pc ProcessControl
	err := db.Pool.QueryRowContext(ctx, query, processName).Scan(
		&pc.ID, &pc.ProcessName, &pc.Status, &pc.StopMode, &pc.LastRunAt, &pc.NextRunAt,
		&pc.ItemsProcessed, &pc.ItemsFailed, &pc.ErrorMessage, &pc.CreatedAt, &pc.UpdatedAt)
	return &pc, err
}

func (db *DB) UpdateProcessControl(ctx context.Context, pc *ProcessControl) error {
	query := `UPDATE process_control SET status = ?, stop_mode = ?, last_run_at = ?, next_run_at = ?, items_processed = ?, items_failed = ?, error_message = ?, updated_at = NOW() WHERE process_name = ?`
	_, err := db.Pool.ExecContext(ctx, query, pc.ProcessName, pc.Status, pc.StopMode, pc.LastRunAt, pc.NextRunAt, pc.ItemsProcessed, pc.ItemsFailed, pc.ErrorMessage)
	return err
}

func (db *DB) IncrementProcessStats(ctx context.Context, processName string, processed, failed int) error {
	query := `UPDATE process_control SET items_processed = items_processed + ?, items_failed = items_failed + ?, updated_at = NOW() WHERE process_name = ?`
	_, err := db.Pool.ExecContext(ctx, query, processed, failed, processName)
	return err
}

// GetChannelByID gets a channel by its internal ID
func (db *DB) GetChannelByID(ctx context.Context, id string) (*Channel, error) {
	query := `SELECT id, channel_id, title, description, playlist_id, shorts_playlist_id, active, created_at, updated_at, last_fetched_at FROM channels WHERE id = ?`
	var ch Channel
	err := db.Pool.QueryRowContext(ctx, query, id).Scan(
		&ch.ID, &ch.ChannelID, &ch.Title, &ch.Description, &ch.PlaylistID, &ch.ShortsPlaylistID, &ch.Active, &ch.CreatedAt, &ch.UpdatedAt, &ch.LastFetchedAt)
	return &ch, err
}