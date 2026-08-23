package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/residentivo/picotador/internal/config"
	"github.com/residentivo/picotador/internal/control"
	"github.com/residentivo/picotador/internal/cutter"
	"github.com/residentivo/picotador/internal/database"
	"github.com/residentivo/picotador/internal/downloader"
	"github.com/residentivo/picotador/internal/fetcher"
	"github.com/residentivo/picotador/internal/logger"
	"github.com/residentivo/picotador/internal/processor"
	"github.com/residentivo/picotador/internal/scheduler"
	"github.com/residentivo/picotador/internal/uploader"
	"github.com/residentivo/picotador/internal/youtube"
)

func main() {
	// Load configuration
	configPath := "configs/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}
	
	// Initialize database
	db, err := database.New(cfg.Database.DSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()
	
	// Initialize schema
	ctx := context.Background()
	if err := db.InitSchema(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize schema: %v\n", err)
		os.Exit(1)
	}
	
	// Initialize logger
	logCfg := &logger.Config{
		Level:      cfg.Logger.Level,
		FilePath:   cfg.Logger.FilePath,
		MaxSizeMB:  cfg.Logger.MaxSizeMB,
		MaxBackups: cfg.Logger.MaxBackups,
	}
	logger.InitDefault(logCfg, db, "picotador")
	log := logger.Default()
	
	log.Info("Picotador starting", "version", "1.0.0")
	
	// Initialize YouTube client
	ytClient, err := youtube.NewClient(cfg.YouTube.APIKey, cfg.Google.TokenFile)
	if err != nil {
		log.Error("Failed to create YouTube client", "error", err)
		os.Exit(1)
	}
	
	// Initialize components
	dlCfg := &downloader.Config{
		YtDlpPath: cfg.Downloader.YtDlpPath,
		OutputDir: cfg.Downloader.OutputDir,
		Quality:   cfg.Downloader.Quality,
	}
	downloader := downloader.New(dlCfg, log)
	
	if err := downloader.CheckYtDlp(); err != nil {
		log.Warn("yt-dlp check failed", "error", err)
	}
	
	ctCfg := &cutter.Config{
		FFmpegPath:    cfg.Cutter.FFmpegPath,
		ShortDuration: cfg.Cutter.ShortDuration,
		OutputDir:     cfg.Cutter.OutputDir,
	}
	cutter := cutter.New(ctCfg, log)
	
	if err := cutter.CheckFFmpeg(); err != nil {
		log.Warn("ffmpeg check failed", "error", err)
	}
	
	upCfg := &uploader.Config{
		UploadDelay: cfg.Uploader.UploadDelay,
		MaxRetries:  cfg.Uploader.MaxRetries,
	}
	uploader := uploader.New(upCfg, ytClient, log)
	
	if err := uploader.CheckUploadTools(); err != nil {
		log.Warn("upload tools check failed", "error", err)
	}
	
	// Initialize fetcher
	fetchCfg := &fetcher.Config{
		ChannelIDs:    cfg.YouTube.ChannelIDs,
		PlaylistPrefix: cfg.YouTube.PlaylistPrefix,
	}
	fetcher := fetcher.New(db, ytClient, log, fetchCfg, nil) // control will be set later
	
	// Initialize processor
	procCfg := &processor.Config{
		BatchSize: 10,
	}
	proc := processor.New(db, ytClient, downloader, cutter, uploader, log, procCfg, nil) // control will be set later
	
	// Initialize control
	ctrlCfg := &control.Config{
		Port:           cfg.Control.Port,
		VerboseLogging: cfg.Control.VerboseLogging,
	}
	ctrl := control.New(db, log, ctrlCfg)
	
	// Set control interface for fetcher and processor
	fetcherControl := &fetcherControlAdapter{ctrl: ctrl}
	processorControl := &processorControlAdapter{ctrl: ctrl}
	
	// We need to update fetcher and processor with control interface
	// Since they're already created, we'll use the control directly in scheduler
	
	// Initialize scheduler
	sched := scheduler.New(log)
	
	// Create fetcher/processor wrappers that implement the scheduler interfaces
	fetcherWrapper := &fetcherWrapper{fetcher: fetcher, control: fetcherControl}
	processorWrapper := &processorWrapper{processor: proc, control: processorControl}
	
	sched.SetFetcher(fetcherWrapper)
	sched.SetProcessor(processorWrapper)
	sched.SetControl(ctrl)
	
	// Set scheduler in control
	ctrl.SetScheduler(sched)
	
	// Start control server
	if err := ctrl.Start(); err != nil {
		log.Error("Failed to start control server", "error", err)
		os.Exit(1)
	}
	
	// Start scheduler
	if err := sched.Start(cfg.Scheduler.FetchIntervalHours, cfg.Scheduler.ProcessIntervalHours); err != nil {
		log.Error("Failed to start scheduler", "error", err)
		os.Exit(1)
	}
	
	log.Info("Picotador started successfully",
		"control_port", cfg.Control.Port,
		"fetch_interval_hours", cfg.Scheduler.FetchIntervalHours,
		"process_interval_hours", cfg.Scheduler.ProcessIntervalHours,
	)
	
	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	<-sigChan
	log.Info("Shutdown signal received")
	
	// Graceful shutdown
	sched.Stop()
	ctrl.Stop()
	
	log.Info("Picotador stopped")
}

// fetcherWrapper implements scheduler.Fetcher
type fetcherWrapper struct {
	fetcher *fetcher.Fetcher
	control fetcher.ControlInterface
}

func (w *fetcherWrapper) FetchAllChannels(ctx context.Context) error {
	return w.fetcher.FetchAllChannels(ctx)
}

func (w *fetcherWrapper) Name() string {
	return w.fetcher.Name()
}

// processorWrapper implements scheduler.Processor
type processorWrapper struct {
	processor *processor.Processor
	control   processor.ControlInterface
}

func (w *processorWrapper) ProcessPendingShorts(ctx context.Context) error {
	return w.processor.ProcessPendingShorts(ctx)
}

func (w *processorWrapper) Name() string {
	return w.processor.Name()
}

// fetcherControlAdapter adapts control.Control to fetcher.ControlInterface
type fetcherControlAdapter struct {
	ctrl *control.Control
}

func (a *fetcherControlAdapter) ShouldStop(processName string) (bool, string) {
	return a.ctrl.ShouldStop(processName)
}

func (a *fetcherControlAdapter) IncrementStats(processName string, processed, failed int) {
	a.ctrl.IncrementStats(processName, processed, failed)
}

// processorControlAdapter adapts control.Control to processor.ControlInterface
type processorControlAdapter struct {
	ctrl *control.Control
}

func (a *processorControlAdapter) ShouldStop(processName string) (bool, string) {
	return a.ctrl.ShouldStop(processName)
}

func (a *processorControlAdapter) IncrementStats(processName string, processed, failed int) {
	a.ctrl.IncrementStats(processName, processed, failed)
}