package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/residentivo/picotador/internal/database"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger wraps slog with database logging
type Logger struct {
	*slog.Logger
	db           *database.DB
	verbose      bool
	verboseMu    sync.RWMutex
	component    string
}

// LogEntry represents a log entry for database storage
type LogEntry struct {
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Component string                 `json:"component"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// New creates a new logger
func New(cfg *Config, db *database.DB, component string) *Logger {
	var handlers []slog.Handler

	// Console handler
	consoleHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLevel(cfg.Level),
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == "time" {
				return slog.String("time", a.Value.Time().Format(time.RFC3339))
			}
			return a
		},
	})
	handlers = append(handlers, consoleHandler)

	// File handler if configured
	if cfg.FilePath != "" {
		// Ensure log directory exists
		if err := os.MkdirAll(filepath.Dir(cfg.FilePath), 0755); err == nil {
			fileHandler := slog.NewJSONHandler(&lumberjack.Logger{
				Filename:   cfg.FilePath,
				MaxSize:    cfg.MaxSizeMB,
				MaxBackups: cfg.MaxBackups,
				MaxAge:     30,
				Compress:   true,
			}, &slog.HandlerOptions{
				Level: parseLevel(cfg.Level),
			})
			handlers = append(handlers, fileHandler)
		}
	}

	// Multi handler
	multiHandler := NewMultiHandler(handlers...)
	
	logger := &Logger{
		Logger:    slog.New(multiHandler),
		db:        db,
		component: component,
	}

	return logger
}

// Config holds logger configuration
type Config struct {
	Level      string
	FilePath   string
	MaxSizeMB  int
	MaxBackups int
}

// MultiHandler dispatches to multiple handlers
type MultiHandler struct {
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (h *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *MultiHandler) Handle(ctx context.Context, record slog.Record) error {
	for _, handler := range h.handlers {
		if err := handler.Handle(ctx, record); err != nil {
			// Don't fail if one handler fails
			fmt.Fprintf(os.Stderr, "log handler error: %v\n", err)
		}
	}
	return nil
}

func (h *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithAttrs(attrs)
	}
	return NewMultiHandler(newHandlers...)
}

func (h *MultiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithGroup(name)
	}
	return NewMultiHandler(newHandlers...)
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// WithComponent returns a logger with a specific component
func (l *Logger) WithComponent(component string) *Logger {
	return &Logger{
		Logger:    l.Logger.With("component", component),
		db:        l.db,
		verbose:   l.verbose,
		component: component,
	}
}

// SetVerbose enables or disables verbose logging
func (l *Logger) SetVerbose(verbose bool) {
	l.verboseMu.Lock()
	defer l.verboseMu.Unlock()
	l.verbose = verbose
}

// IsVerbose returns whether verbose logging is enabled
func (l *Logger) IsVerbose() bool {
	l.verboseMu.RLock()
	defer l.verboseMu.RUnlock()
	return l.verbose
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...any) {
	l.log(slog.LevelDebug, msg, args...)
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...any) {
	l.log(slog.LevelInfo, msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...any) {
	l.log(slog.LevelWarn, msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...any) {
	l.log(slog.LevelError, msg, args...)
}

func (l *Logger) log(level slog.Level, msg string, args ...any) {
	// Log to console/file
	l.Logger.Log(context.Background(), level, msg, args...)

	// Log to database if available
	if l.db != nil {
		go l.logToDB(level, msg, args...)
	}
}

func (l *Logger) logToDB(level slog.Level, msg string, args ...any) {
	// Build metadata from args
	metadata := make(map[string]interface{})
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key, ok := args[i].(string)
			if ok {
				metadata[key] = args[i+1]
			}
		}
	}

	metadataJSON, _ := json.Marshal(metadata)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := l.db.Log(ctx, level.String(), msg, l.component, string(metadataJSON)); err != nil {
		fmt.Fprintf(os.Stderr, "failed to log to database: %v\n", err)
	}
}

// Verbose logs a message only if verbose mode is enabled
func (l *Logger) Verbose(msg string, args ...any) {
	if l.IsVerbose() {
		l.Debug(msg, args...)
	}
}

// Global logger instance
var (
	defaultLogger *Logger
	loggerMu      sync.Mutex
)

// InitDefault initializes the default logger
func InitDefault(cfg *Config, db *database.DB, component string) {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	defaultLogger = New(cfg, db, component)
}

// Default returns the default logger
func Default() *Logger {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	if defaultLogger == nil {
		defaultLogger = New(&Config{Level: "info"}, nil, "default")
	}
	return defaultLogger
}

// Helper functions for backward compatibility
func Debug(msg string, args ...any) {
	Default().Debug(msg, args...)
}

func Info(msg string, args ...any) {
	Default().Info(msg, args...)
}

func Warn(msg string, args ...any) {
	Default().Warn(msg, args...)
}

func Error(msg string, args ...any) {
	Default().Error(msg, args...)
}

func Verbose(msg string, args ...any) {
	Default().Verbose(msg, args...)
}

func SetVerbose(verbose bool) {
	Default().SetVerbose(verbose)
}

func IsVerbose() bool {
	return Default().IsVerbose()
}