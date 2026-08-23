package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config holds all application configuration
type Config struct {
	Database   DatabaseConfig   `yaml:"database"`
	Google     GoogleConfig     `yaml:"google"`
	YouTube    YouTubeConfig    `yaml:"youtube"`
	Downloader DownloaderConfig `yaml:"downloader"`
	Cutter     CutterConfig     `yaml:"cutter"`
	Uploader   UploaderConfig   `yaml:"uploader"`
	Scheduler  SchedulerConfig  `yaml:"scheduler"`
	Control    ControlConfig    `yaml:"control"`
	Logger     LoggerConfig     `yaml:"logger"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	SSLMode  string `yaml:"sslmode"`
}

type GoogleConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
	TokenFile    string `yaml:"token_file"`
}

type YouTubeConfig struct {
	APIKey        string `yaml:"api_key"`
	ChannelIDs    string `yaml:"channel_ids"`
	PlaylistPrefix string `yaml:"playlist_prefix"`
}

type DownloaderConfig struct {
	YtDlpPath string `yaml:"yt_dlp_path"`
	OutputDir string `yaml:"output_dir"`
	Quality   string `yaml:"quality"`
}

type CutterConfig struct {
	FFmpegPath     string `yaml:"ffmpeg_path"`
	ShortDuration  int    `yaml:"short_duration"`
	OutputDir      string `yaml:"output_dir"`
}

type UploaderConfig struct {
	UploadDelay int `yaml:"upload_delay"`
	MaxRetries  int `yaml:"max_retries"`
}

type SchedulerConfig struct {
	FetchIntervalHours   int `yaml:"fetch_interval_hours"`
	ProcessIntervalHours int `yaml:"process_interval_hours"`
}

type ControlConfig struct {
	Port           int  `yaml:"port"`
	VerboseLogging bool `yaml:"verbose_logging"`
}

type LoggerConfig struct {
	Level      string `yaml:"level"`
	FilePath   string `yaml:"file_path"`
	MaxSizeMB  int    `yaml:"max_size_mb"`
	MaxBackups int    `yaml:"max_backups"`
}

// Load loads configuration from YAML file and environment variables
func Load(configPath string) (*Config, error) {
	// Load .env file if exists
	if err := godotenv.Load(); err != nil {
		// .env is optional
	}

	// Read YAML config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	// Expand environment variables in YAML
	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, err
	}

	// Override with environment variables
	overrideFromEnv(&cfg)

	// Set defaults
	setDefaults(&cfg)

	// Resolve relative paths
	resolvePaths(&cfg, filepath.Dir(configPath))

	return &cfg, nil
}

func overrideFromEnv(cfg *Config) {
	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		// parse int
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.Name = v
	}
	if v := os.Getenv("GOOGLE_CLIENT_ID"); v != "" {
		cfg.Google.ClientID = v
	}
	if v := os.Getenv("GOOGLE_CLIENT_SECRET"); v != "" {
		cfg.Google.ClientSecret = v
	}
	if v := os.Getenv("YOUTUBE_API_KEY"); v != "" {
		cfg.YouTube.APIKey = v
	}
	if v := os.Getenv("CHANNEL_IDS"); v != "" {
		cfg.YouTube.ChannelIDs = v
	}
	if v := os.Getenv("CONTROL_PORT"); v != "" {
		// parse int
	}
	if v := os.Getenv("VERBOSE_LOGGING"); v != "" {
		cfg.Control.VerboseLogging = v == "true" || v == "1"
	}
}

func setDefaults(cfg *Config) {
	if cfg.Database.Port == 0 {
		cfg.Database.Port = 5432
	}
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "disable"
	}
	if cfg.Downloader.YtDlpPath == "" {
		cfg.Downloader.YtDlpPath = "yt-dlp"
	}
	if cfg.Downloader.Quality == "" {
		cfg.Downloader.Quality = "best[height<=720]"
	}
	if cfg.Cutter.FFmpegPath == "" {
		cfg.Cutter.FFmpegPath = "ffmpeg"
	}
	if cfg.Cutter.ShortDuration == 0 {
		cfg.Cutter.ShortDuration = 15
	}
	if cfg.Uploader.UploadDelay == 0 {
		cfg.Uploader.UploadDelay = 30
	}
	if cfg.Uploader.MaxRetries == 0 {
		cfg.Uploader.MaxRetries = 3
	}
	if cfg.Scheduler.FetchIntervalHours == 0 {
		cfg.Scheduler.FetchIntervalHours = 1
	}
	if cfg.Scheduler.ProcessIntervalHours == 0 {
		cfg.Scheduler.ProcessIntervalHours = 1
	}
	if cfg.Control.Port == 0 {
		cfg.Control.Port = 8080
	}
	if cfg.Logger.Level == "" {
		cfg.Logger.Level = "info"
	}
	if cfg.Logger.MaxSizeMB == 0 {
		cfg.Logger.MaxSizeMB = 100
	}
	if cfg.Logger.MaxBackups == 0 {
		cfg.Logger.MaxBackups = 5
	}
}

func resolvePaths(cfg *Config, configDir string) {
	if cfg.Google.TokenFile != "" && !filepath.IsAbs(cfg.Google.TokenFile) {
		cfg.Google.TokenFile = filepath.Join(configDir, cfg.Google.TokenFile)
	}
	if cfg.Downloader.OutputDir != "" && !filepath.IsAbs(cfg.Downloader.OutputDir) {
		cfg.Downloader.OutputDir = filepath.Join(configDir, "..", cfg.Downloader.OutputDir)
	}
	if cfg.Cutter.OutputDir != "" && !filepath.IsAbs(cfg.Cutter.OutputDir) {
		cfg.Cutter.OutputDir = filepath.Join(configDir, "..", cfg.Cutter.OutputDir)
	}
	if cfg.Logger.FilePath != "" && !filepath.IsAbs(cfg.Logger.FilePath) {
		cfg.Logger.FilePath = filepath.Join(configDir, "..", cfg.Logger.FilePath)
	}
}

// DatabaseDSN returns the PostgreSQL connection string
func (c *DatabaseConfig) DSN() string {
	return "postgres://" + c.User + ":" + c.Password + "@" + c.Host + ":" + 
		string(rune(c.Port)) + "/" + c.Name + "?sslmode=" + c.SSLMode
}