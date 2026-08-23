package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// DB wraps the database connection pool
type DB struct {
	Pool *pgxpool.Pool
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
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	return &DB{Pool: pool}, nil
}

// Close closes the database connection pool
func (db *DB) Close() {
	db.Pool.Close()
}

// InitSchema creates the database schema
func (db *DB) InitSchema(ctx context.Context) error {
	queries := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`,
		
		`CREATE TABLE IF NOT EXISTS channels (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			channel_id VARCHAR(255) UNIQUE NOT NULL,
			title VARCHAR(500),
			description TEXT,
			playlist_id VARCHAR(255),
			shorts_playlist_id VARCHAR(255),
			active BOOLEAN DEFAULT true,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			last_fetched_at TIMESTAMP WITH TIME ZONE
		);`,

		`CREATE TABLE IF NOT EXISTS videos (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			channel_id UUID NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
			video_id VARCHAR(255) NOT NULL,
			title VARCHAR(1000),
			description TEXT,
			published_at TIMESTAMP WITH TIME ZONE,
			duration INTEGER DEFAULT 0,
			thumbnail_url VARCHAR(1000),
			view_count BIGINT DEFAULT 0,
			like_count BIGINT DEFAULT 0,
			shorts_generated BOOLEAN DEFAULT false,
			downloaded_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			UNIQUE(channel_id, video_id)
		);`,

		`CREATE INDEX IF NOT EXISTS idx_videos_channel_id ON videos(channel_id);`,
		`CREATE INDEX IF NOT EXISTS idx_videos_shorts_generated ON videos(shorts_generated);`,
		`CREATE INDEX IF NOT EXISTS idx_videos_published_at ON videos(published_at DESC);`,

		`CREATE TABLE IF NOT EXISTS shorts (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			video_id UUID NOT NULL REFERENCES videos(id) ON DELETE CASCADE,
			short_video_id VARCHAR(255),
			start_time INTEGER NOT NULL,
			end_time INTEGER NOT NULL,
			title VARCHAR(1000),
			description TEXT,
			uploaded_at TIMESTAMP WITH TIME ZONE,
			status VARCHAR(50) DEFAULT 'pending',
			error_message TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);`,

		`CREATE INDEX IF NOT EXISTS idx_shorts_video_id ON shorts(video_id);`,
		`CREATE INDEX IF NOT EXISTS idx_shorts_status ON shorts(status);`,

		`CREATE TABLE IF NOT EXISTS logs (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			level VARCHAR(20) NOT NULL,
			message TEXT NOT NULL,
			component VARCHAR(100),
			metadata JSONB,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);`,

		`CREATE INDEX IF NOT EXISTS idx_logs_created_at ON logs(created_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_logs_level ON logs(level);`,

		`CREATE TABLE IF NOT EXISTS process_control (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			process_name VARCHAR(50) UNIQUE NOT NULL,
			status VARCHAR(20) DEFAULT 'stopped',
			stop_mode VARCHAR(20) DEFAULT 'immediate',
			last_run_at TIMESTAMP WITH TIME ZONE,
			next_run_at TIMESTAMP WITH TIME ZONE,
			items_processed INTEGER DEFAULT 0,
			items_failed INTEGER DEFAULT 0,
			error_message TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);`,

		`INSERT INTO process_control (process_name, status) VALUES 
			('fetcher', 'stopped'),
			('processor', 'stopped')
		ON CONFLICT (process_name) DO NOTHING;`,
	}

	for _, query := range queries {
		if _, err := db.Pool.Exec(ctx, query); err != nil {
			return fmt.Errorf("execute query: %w", err)
		}
	}

	return nil
}

// Channel operations

func (db *DB) CreateChannel(ctx context.Context, ch *Channel) error {
	query := `
		INSERT INTO channels (channel_id, title, description, playlist_id, shorts_playlist_id, active)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (channel_id) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			playlist_id = EXCLUDED.playlist_id,
			shorts_playlist_id = EXCLUDED.shorts_playlist_id,
			active = EXCLUDED.active,
			updated_at = NOW()
		RETURNING id, created_at, updated_at`
	
	return db.Pool.QueryRow(ctx, query, ch.ChannelID, ch.Title, ch.Description, 
		ch.PlaylistID, ch.ShortsPlaylistID, ch.Active).Scan(&ch.ID, &ch.CreatedAt, &ch.UpdatedAt)
}

func (db *DB) GetActiveChannels(ctx context.Context) ([]*Channel, error) {
	query := `SELECT id, channel_id, title, description, playlist_id, shorts_playlist_id, active, created_at, updated_at, last_fetched_at FROM channels WHERE active = true`
	rows, err := db.Pool.Query(ctx, query)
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
	query := `UPDATE channels SET last_fetched_at = NOW(), updated_at = NOW() WHERE channel_id = $1`
	_, err := db.Pool.Exec(ctx, query, channelID)
	return err
}

func (db *DB) UpdateChannelPlaylists(ctx context.Context, channelID, playlistID, shortsPlaylistID string) error {
	query := `UPDATE channels SET playlist_id = $2, shorts_playlist_id = $3, updated_at = NOW() WHERE channel_id = $1`
	_, err := db.Pool.Exec(ctx, query, channelID, playlistID, shortsPlaylistID)
	return err
}

// Video operations

func (db *DB) CreateVideo(ctx context.Context, v *Video) error {
	query := `
		INSERT INTO videos (channel_id, video_id, title, description, published_at, duration, thumbnail_url, view_count, like_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (channel_id, video_id) DO NOTHING
		RETURNING id, created_at, updated_at`
	
	err := db.Pool.QueryRow(ctx, query, v.ChannelID, v.VideoID, v.Title, v.Description,
		v.PublishedAt, v.Duration, v.ThumbnailURL, v.ViewCount, v.LikeCount).Scan(&v.ID, &v.CreatedAt, &v.UpdatedAt)
	
	// If video already exists, err will be sql.ErrNoRows - not an error for us
	if err == sql.ErrNoRows {
		return nil // Video already exists
	}
	return err
}

func (db *DB) VideoExists(ctx context.Context, channelID, videoID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM videos WHERE channel_id = $1 AND video_id = $2)`
	var exists bool
	err := db.Pool.QueryRow(ctx, query, channelID, videoID).Scan(&exists)
	return exists, err
}

func (db *DB) GetVideosWithoutShorts(ctx context.Context, limit int) ([]*Video, error) {
	query := `
		SELECT id, channel_id, video_id, title, description, published_at, duration, thumbnail_url, view_count, like_count, shorts_generated, downloaded_at, created_at, updated_at
		FROM videos
		WHERE shorts_generated = false
		ORDER BY published_at DESC
		LIMIT $1`
	
	rows, err := db.Pool.Query(ctx, query, limit)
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
	query := `UPDATE videos SET shorts_generated = true, updated_at = NOW() WHERE id = $1`
	_, err := db.Pool.Exec(ctx, query, videoID)
	return err
}

func (db *DB) UpdateVideoDownloaded(ctx context.Context, videoID string) error {
	query := `UPDATE videos SET downloaded_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := db.Pool.Exec(ctx, query, videoID)
	return err
}

// Short operations

func (db *DB) CreateShort(ctx context.Context, s *Short) error {
	query := `
		INSERT INTO shorts (video_id, start_time, end_time, title, description, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`
	
	return db.Pool.QueryRow(ctx, query, s.VideoID, s.StartTime, s.EndTime, s.Title, s.Description, s.Status).
		Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (db *DB) GetPendingShorts(ctx context.Context, limit int) ([]*Short, error) {
	query := `
		SELECT id, video_id, short_video_id, start_time, end_time, title, description, uploaded_at, status, error_message, created_at, updated_at
		FROM shorts
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1`
	
	rows, err := db.Pool.Query(ctx, query, limit)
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
	query := `UPDATE shorts SET status = $2, short_video_id = $3, error_message = $4, updated_at = NOW() WHERE id = $1`
	if status == "uploaded" {
		query = `UPDATE shorts SET status = $2, short_video_id = $3, error_message = $4, uploaded_at = NOW(), updated_at = NOW() WHERE id = $1`
	}
	_, err := db.Pool.Exec(ctx, query, shortID, status, shortVideoID, errorMsg)
	return err
}

// Log operations

func (db *DB) Log(ctx context.Context, level, message, component, metadata string) error {
	query := `INSERT INTO logs (level, message, component, metadata) VALUES ($1, $2, $3, $4)`
	_, err := db.Pool.Exec(ctx, query, level, message, component, metadata)
	return err
}

func (db *DB) GetLogs(ctx context.Context, level string, limit, offset int) ([]*LogEntry, error) {
	query := `SELECT id, level, message, component, metadata, created_at FROM logs`
	args := []interface{}{}
	
	if level != "" {
		query += ` WHERE level = $1`
		args = append(args, level)
		query += ` ORDER BY created_at DESC LIMIT $2 OFFSET $3`
		args = append(args, limit, offset)
	} else {
		query += ` ORDER BY created_at DESC LIMIT $1 OFFSET $2`
		args = append(args, limit, offset)
	}
	
	rows, err := db.Pool.Query(ctx, query, args...)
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
	query := `SELECT id, process_name, status, stop_mode, last_run_at, next_run_at, items_processed, items_failed, error_message, created_at, updated_at FROM process_control WHERE process_name = $1`
	var pc ProcessControl
	err := db.Pool.QueryRow(ctx, query, processName).Scan(&pc.ID, &pc.ProcessName, &pc.Status, &pc.StopMode, &pc.LastRunAt, &pc.NextRunAt, &pc.ItemsProcessed, &pc.ItemsFailed, &pc.ErrorMessage, &pc.CreatedAt, &pc.UpdatedAt)
	return &pc, err
}

func (db *DB) UpdateProcessControl(ctx context.Context, pc *ProcessControl) error {
	query := `UPDATE process_control SET status = $2, stop_mode = $3, last_run_at = $4, next_run_at = $5, items_processed = $6, items_failed = $7, error_message = $8, updated_at = NOW() WHERE process_name = $1`
	_, err := db.Pool.Exec(ctx, query, pc.ProcessName, pc.Status, pc.StopMode, pc.LastRunAt, pc.NextRunAt, pc.ItemsProcessed, pc.ItemsFailed, pc.ErrorMessage)
	return err
}

func (db *DB) IncrementProcessStats(ctx context.Context, processName string, processed, failed int) error {
	query := `UPDATE process_control SET items_processed = items_processed + $2, items_failed = items_failed + $3, updated_at = NOW() WHERE process_name = $1`
	_, err := db.Pool.Exec(ctx, query, processName, processed, failed)
	return err
}

// GetChannelByID gets a channel by its internal ID
func (db *DB) GetChannelByID(ctx context.Context, id string) (*Channel, error) {
	query := `SELECT id, channel_id, title, description, playlist_id, shorts_playlist_id, active, created_at, updated_at, last_fetched_at FROM channels WHERE id = $1`
	var ch Channel
	err := db.Pool.QueryRow(ctx, query, id).Scan(&ch.ID, &ch.ChannelID, &ch.Title, &ch.Description, &ch.PlaylistID, &ch.ShortsPlaylistID, &ch.Active, &ch.CreatedAt, &ch.UpdatedAt, &ch.LastFetchedAt)
	return &ch, err
}