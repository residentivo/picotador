package control

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/residentivo/picotador/internal/database"
	"github.com/residentivo/picotador/internal/logger"
	"github.com/residentivo/picotador/internal/scheduler"
)

// Control manages the HTTP control API and process state
type Control struct {
	db         *database.DB
	logger     *logger.Logger
	scheduler  *scheduler.Scheduler
	config     *Config
	server     *http.Server
	
	// Process state
	mu         sync.RWMutex
	fetcherState  ProcessState
	processorState ProcessState
}

// Config holds control configuration
type Config struct {
	Port           int
	VerboseLogging bool
}

// ProcessState represents the state of a process
type ProcessState struct {
	Name       string
	Status     string // running, stopped, stopping, draining
	StopMode   string // immediate, drain
	LastRun    *time.Time
	NextRun    *time.Time
	Processed  int
	Failed     int
	Error      string
}

// New creates a new control instance
func New(db *database.DB, log *logger.Logger, cfg *Config) *Control {
	return &Control{
		db:     db,
		logger: log.WithComponent("control"),
		config: cfg,
		fetcherState: ProcessState{
			Name:     "fetcher",
			Status:   "stopped",
			StopMode: "immediate",
		},
		processorState: ProcessState{
			Name:     "processor",
			Status:   "stopped",
			StopMode: "immediate",
		},
	}
}

// SetScheduler sets the scheduler
func (c *Control) SetScheduler(s *scheduler.Scheduler) {
	c.scheduler = s
}

// Start starts the HTTP server
func (c *Control) Start() error {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(c.loggingMiddleware())
	
	// API routes
	api := router.Group("/api/v1")
	{
		// Process control
		api.GET("/status", c.getStatus)
		api.POST("/fetcher/stop", c.stopFetcher)
		api.POST("/fetcher/start", c.startFetcher)
		api.POST("/processor/stop", c.stopProcessor)
		api.POST("/processor/start", c.startProcessor)
		
		// Logs
		api.GET("/logs", c.getLogs)
		api.POST("/logs/verbose", c.toggleVerbose)
		
		// Stats
		api.GET("/stats", c.getStats)
	}
	
	// Health check
	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	
	c.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", c.config.Port),
		Handler: router,
	}
	
	c.logger.Info("starting control server", "port", c.config.Port)
	
	go func() {
		if err := c.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			c.logger.Error("control server error", "error", err)
		}
	}()
	
	return nil
}

// Stop stops the HTTP server
func (c *Control) Stop() error {
	if c.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return c.server.Shutdown(ctx)
	}
	return nil
}

// loggingMiddleware logs HTTP requests
func (c *Control) loggingMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		
		if c.config.VerboseLogging || ctx.Request.URL.Path != "/health" {
			c.logger.Info("HTTP request",
				"method", ctx.Request.Method,
				"path", ctx.Request.URL.Path,
				"status", ctx.Writer.Status(),
				"duration", time.Since(start),
				"ip", ctx.ClientIP(),
			)
		}
	}
}

// getStatus returns the status of all processes
func (c *Control) getStatus(ctx *gin.Context) {
	c.mu.RLock()
	fetcher := c.fetcherState
	processor := c.processorState
	c.mu.RUnlock()
	
	schedulerStatus := &scheduler.SchedulerStatus{}
	if c.scheduler != nil {
		schedulerStatus = c.scheduler.GetStatus()
	}
	
	ctx.JSON(http.StatusOK, gin.H{
		"fetcher":   fetcher,
		"processor": processor,
		"scheduler": schedulerStatus,
	})
}

// StopRequest represents a stop request
type StopRequest struct {
	Mode string `json:"mode" binding:"oneof=immediate drain"`
}

// stopFetcher stops the fetcher process
func (c *Control) stopFetcher(ctx *gin.Context) {
	var req StopRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	mode := req.Mode
	if mode == "" {
		mode = "immediate"
	}
	
	c.mu.Lock()
	c.fetcherState.Status = "stopping"
	c.fetcherState.StopMode = mode
	c.mu.Unlock()
	
	if c.scheduler != nil {
		if err := c.scheduler.StopFetcher(mode); err != nil {
			c.logger.Error("failed to stop fetcher", "error", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	
	c.mu.Lock()
	c.fetcherState.Status = "stopped"
	c.mu.Unlock()
	
	// Update database
	go c.updateProcessControl("fetcher", "stopped", mode)
	
	ctx.JSON(http.StatusOK, gin.H{
		"message": "fetcher stopped",
		"mode":    mode,
	})
}

// startFetcher starts the fetcher process
func (c *Control) startFetcher(ctx *gin.Context) {
	var req struct {
		IntervalHours int `json:"interval_hours"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	interval := req.IntervalHours
	if interval <= 0 {
		interval = 1
	}
	
	c.mu.Lock()
	c.fetcherState.Status = "running"
	c.mu.Unlock()
	
	if c.scheduler != nil {
		if err := c.scheduler.ResumeFetcher(interval); err != nil {
			c.logger.Error("failed to start fetcher", "error", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	
	go c.updateProcessControl("fetcher", "running", "")
	
	ctx.JSON(http.StatusOK, gin.H{
		"message":        "fetcher started",
		"interval_hours": interval,
	})
}

// stopProcessor stops the processor process
func (c *Control) stopProcessor(ctx *gin.Context) {
	var req StopRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	mode := req.Mode
	if mode == "" {
		mode = "immediate"
	}
	
	c.mu.Lock()
	c.processorState.Status = "stopping"
	c.processorState.StopMode = mode
	c.mu.Unlock()
	
	if c.scheduler != nil {
		if err := c.scheduler.StopProcessor(mode); err != nil {
			c.logger.Error("failed to stop processor", "error", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	
	c.mu.Lock()
	c.processorState.Status = "stopped"
	c.mu.Unlock()
	
	go c.updateProcessControl("processor", "stopped", mode)
	
	ctx.JSON(http.StatusOK, gin.H{
		"message": "processor stopped",
		"mode":    mode,
	})
}

// startProcessor starts the processor process
func (c *Control) startProcessor(ctx *gin.Context) {
	var req struct {
		IntervalHours int `json:"interval_hours"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	interval := req.IntervalHours
	if interval <= 0 {
		interval = 1
	}
	
	c.mu.Lock()
	c.processorState.Status = "running"
	c.mu.Unlock()
	
	if c.scheduler != nil {
		if err := c.scheduler.ResumeProcessor(interval); err != nil {
			c.logger.Error("failed to start processor", "error", err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	
	go c.updateProcessControl("processor", "running", "")
	
	ctx.JSON(http.StatusOK, gin.H{
		"message":        "processor started",
		"interval_hours": interval,
	})
}

// getLogs returns log entries
func (c *Control) getLogs(ctx *gin.Context) {
	level := ctx.Query("level")
	limit := 100
	offset := 0
	
	if l := ctx.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}
	if o := ctx.Query("offset"); o != "" {
		fmt.Sscanf(o, "%d", &offset)
	}
	
	logs, err := c.db.GetLogs(ctx, level, limit, offset)
	if err != nil {
		c.logger.Error("failed to get logs", "error", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	ctx.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"count": len(logs),
	})
}

// toggleVerbose toggles verbose logging
func (c *Control) toggleVerbose(ctx *gin.Context) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.config.VerboseLogging = req.Enabled
	c.logger.SetVerbose(req.Enabled)
	
	ctx.JSON(http.StatusOK, gin.H{
		"verbose_logging": c.config.VerboseLogging,
	})
}

// getStats returns processing statistics
func (c *Control) getStats(ctx *gin.Context) {
	fetcherCtrl, _ := c.db.GetProcessControl(ctx, "fetcher")
	processorCtrl, _ := c.db.GetProcessControl(ctx, "processor")
	
	ctx.JSON(http.StatusOK, gin.H{
		"fetcher":   fetcherCtrl,
		"processor": processorCtrl,
	})
}

// ShouldStop checks if a process should stop
func (c *Control) ShouldStop(processName string) (bool, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	var state ProcessState
	switch processName {
	case "fetcher":
		state = c.fetcherState
	case "processor":
		state = c.processorState
	default:
		return false, ""
	}
	
	return state.Status == "stopping" || state.Status == "draining", state.StopMode
}

// IncrementStats increments process statistics
func (c *Control) IncrementStats(processName string, processed, failed int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	switch processName {
	case "fetcher":
		c.fetcherState.Processed += processed
		c.fetcherState.Failed += failed
	case "processor":
		c.processorState.Processed += processed
		c.processorState.Failed += failed
	}
	
	// Update database asynchronously
	go c.db.IncrementProcessStats(context.Background(), processName, processed, failed)
}

// updateProcessControl updates the process control in database
func (c *Control) updateProcessControl(name, status, stopMode string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	pc, err := c.db.GetProcessControl(ctx, name)
	if err != nil {
		c.logger.Error("failed to get process control", "name", name, "error", err)
		return
	}
	
	pc.Status = status
	pc.StopMode = stopMode
	now := time.Now()
	pc.LastRunAt = &now
	
	if err := c.db.UpdateProcessControl(ctx, pc); err != nil {
		c.logger.Error("failed to update process control", "name", name, "error", err)
	}
}

// GetFetcherState returns the fetcher state
func (c *Control) GetFetcherState() ProcessState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.fetcherState
}

// GetProcessorState returns the processor state
func (c *Control) GetProcessorState() ProcessState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.processorState
}

// SetFetcherState sets the fetcher state
func (c *Control) SetFetcherState(state ProcessState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fetcherState = state
}

// SetProcessorState sets the processor state
func (c *Control) SetProcessorState(state ProcessState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.processorState = state
}