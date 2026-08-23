package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/residentivo/picotador/internal/database"
	"github.com/residentivo/picotador/internal/logger"
	"github.com/robfig/cron/v3"
)

// Scheduler manages scheduled tasks
type Scheduler struct {
	cron       *cron.Cron
	fetcher    *Fetcher
	processor  *Processor
	control    *Control
	logger     *logger.Logger
	mu         sync.RWMutex
	fetchJobID cron.EntryID
	procJobID  cron.EntryID
	running    bool
}

// Fetcher interface for the video fetcher
type Fetcher interface {
	FetchAllChannels(ctx context.Context) error
	Name() string
}

// Processor interface for the shorts processor
type Processor interface {
	ProcessPendingShorts(ctx context.Context) error
	Name() string
}

// Control interface for process control
type Control interface {
	GetProcessStatus(name string) (*ProcessStatus, error)
	SetProcessStatus(name string, status ProcessStatus) error
}

// ProcessStatus represents the status of a process
type ProcessStatus struct {
	Name       string
	Status     string // running, stopped, stopping, draining
	StopMode   string // immediate, drain
	LastRun    *time.Time
	NextRun    *time.Time
	Processed  int
	Failed     int
	Error      string
}

// New creates a new scheduler
func New(log *logger.Logger) *Scheduler {
	c := cron.New(cron.WithSeconds())
	
	return &Scheduler{
		cron:   c,
		logger: log.WithComponent("scheduler"),
	}
}

// SetFetcher sets the fetcher
func (s *Scheduler) SetFetcher(f *Fetcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fetcher = f
}

// SetProcessor sets the processor
func (s *Scheduler) SetProcessor(p *Processor) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.processor = p
}

// SetControl sets the control interface
func (s *Scheduler) SetControl(c *Control) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.control = c
}

// Start starts the scheduler
func (s *Scheduler) Start(fetchIntervalHours, processIntervalHours int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.running {
		return fmt.Errorf("scheduler already running")
	}
	
	if s.fetcher == nil {
		return fmt.Errorf("fetcher not set")
	}
	
	if s.processor == nil {
		return fmt.Errorf("processor not set")
	}
	
	// Schedule fetcher
	fetchSpec := fmt.Sprintf("@every %dh", fetchIntervalHours)
	fetchJobID, err := s.cron.AddFunc(fetchSpec, s.runFetcher)
	if err != nil {
		return fmt.Errorf("add fetcher job: %w", err)
	}
	s.fetchJobID = fetchJobID
	
	// Schedule processor
	procSpec := fmt.Sprintf("@every %dh", processIntervalHours)
	procJobID, err := s.cron.AddFunc(procSpec, s.runProcessor)
	if err != nil {
		return fmt.Errorf("add processor job: %w", err)
	}
	s.procJobID = procJobID
	
	s.cron.Start()
	s.running = true
	
	s.logger.Info("scheduler started", "fetch_interval_hours", fetchIntervalHours, "process_interval_hours", processIntervalHours)
	
	// Run initial fetch
	go s.runFetcher()
	
	// Run initial process
	go s.runProcessor()
	
	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.running {
		return
	}
	
	s.cron.Stop()
	s.running = false
	s.logger.Info("scheduler stopped")
}

// runFetcher runs the fetcher job
func (s *Scheduler) runFetcher() {
	s.mu.RLock()
	fetcher := s.fetcher
	control := s.control
	s.mu.RUnlock()
	
	if fetcher == nil {
		return
	}
	
	ctx := context.Background()
	s.logger.Info("starting scheduled fetch", "fetcher", fetcher.Name())
	
	// Update process control status
	if control != nil {
		control.SetProcessStatus(fetcher.Name(), ProcessStatus{
			Name:     fetcher.Name(),
			Status:   "running",
			LastRun:  timePtr(time.Now()),
			NextRun:  timePtr(time.Now().Add(time.Hour)),
		})
	}
	
	start := time.Now()
	err := fetcher.FetchAllChannels(ctx)
	duration := time.Since(start)
	
	if err != nil {
		s.logger.Error("fetch failed", "error", err, "duration", duration)
		if control != nil {
			control.SetProcessStatus(fetcher.Name(), ProcessStatus{
				Name:   fetcher.Name(),
				Status: "stopped",
				Error:  err.Error(),
			})
		}
	} else {
		s.logger.Info("fetch completed", "duration", duration)
		if control != nil {
			control.SetProcessStatus(fetcher.Name(), ProcessStatus{
				Name:   fetcher.Name(),
				Status: "stopped",
			})
		}
	}
}

// runProcessor runs the processor job
func (s *Scheduler) runProcessor() {
	s.mu.RLock()
	processor := s.processor
	control := s.control
	s.mu.RUnlock()
	
	if processor == nil {
		return
	}
	
	ctx := context.Background()
	s.logger.Info("starting scheduled process", "processor", processor.Name())
	
	// Update process control status
	if control != nil {
		control.SetProcessStatus(processor.Name(), ProcessStatus{
			Name:     processor.Name(),
			Status:   "running",
			LastRun:  timePtr(time.Now()),
			NextRun:  timePtr(time.Now().Add(time.Hour)),
		})
	}
	
	start := time.Now()
	err := processor.ProcessPendingShorts(ctx)
	duration := time.Since(start)
	
	if err != nil {
		s.logger.Error("process failed", "error", err, "duration", duration)
		if control != nil {
			control.SetProcessStatus(processor.Name(), ProcessStatus{
				Name:   processor.Name(),
				Status: "stopped",
				Error:  err.Error(),
			})
		}
	} else {
		s.logger.Info("process completed", "duration", duration)
		if control != nil {
			control.SetProcessStatus(processor.Name(), ProcessStatus{
				Name:   processor.Name(),
				Status: "stopped",
			})
		}
	}
}

// StopFetcher stops the fetcher
func (s *Scheduler) StopFetcher(mode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.fetchJobID != 0 {
		s.cron.Remove(s.fetchJobID)
		s.fetchJobID = 0
	}
	
	if s.control != nil {
		s.control.SetProcessStatus("fetcher", ProcessStatus{
			Name:     "fetcher",
			Status:   "stopped",
			StopMode: mode,
		})
	}
	
	s.logger.Info("fetcher stopped", "mode", mode)
	return nil
}

// StopProcessor stops the processor
func (s *Scheduler) StopProcessor(mode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.procJobID != 0 {
		s.cron.Remove(s.procJobID)
		s.procJobID = 0
	}
	
	if s.control != nil {
		s.control.SetProcessStatus("processor", ProcessStatus{
			Name:     "processor",
			Status:   "stopped",
			StopMode: mode,
		})
	}
	
	s.logger.Info("processor stopped", "mode", mode)
	return nil
}

// ResumeFetcher resumes the fetcher
func (s *Scheduler) ResumeFetcher(intervalHours int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.fetchJobID != 0 {
		return fmt.Errorf("fetcher already running")
	}
	
	if s.fetcher == nil {
		return fmt.Errorf("fetcher not set")
	}
	
	fetchSpec := fmt.Sprintf("@every %dh", intervalHours)
	fetchJobID, err := s.cron.AddFunc(fetchSpec, s.runFetcher)
	if err != nil {
		return fmt.Errorf("add fetcher job: %w", err)
	}
	s.fetchJobID = fetchJobID
	
	if s.control != nil {
		s.control.SetProcessStatus("fetcher", ProcessStatus{
			Name:   "fetcher",
			Status: "stopped",
		})
	}
	
	s.logger.Info("fetcher resumed", "interval_hours", intervalHours)
	return nil
}

// ResumeProcessor resumes the processor
func (s *Scheduler) ResumeProcessor(intervalHours int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.procJobID != 0 {
		return fmt.Errorf("processor already running")
	}
	
	if s.processor == nil {
		return fmt.Errorf("processor not set")
	}
	
	procSpec := fmt.Sprintf("@every %dh", intervalHours)
	procJobID, err := s.cron.AddFunc(procSpec, s.runProcessor)
	if err != nil {
		return fmt.Errorf("add processor job: %w", err)
	}
	s.procJobID = procJobID
	
	if s.control != nil {
		s.control.SetProcessStatus("processor", ProcessStatus{
			Name:   "processor",
			Status: "stopped",
		})
	}
	
	s.logger.Info("processor resumed", "interval_hours", intervalHours)
	return nil
}

// GetStatus returns the scheduler status
func (s *Scheduler) GetStatus() *SchedulerStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	entries := s.cron.Entries()
	var nextFetch, nextProc *time.Time
	
	for _, entry := range entries {
		if entry.ID == s.fetchJobID {
			nextFetch = &entry.Next
		}
		if entry.ID == s.procJobID {
			nextProc = &entry.Next
		}
	}
	
	return &SchedulerStatus{
		Running:    s.running,
		FetchJobID: s.fetchJobID,
		ProcJobID:  s.procJobID,
		NextFetch:  nextFetch,
		NextProc:   nextProc,
	}
}

// SchedulerStatus represents the scheduler status
type SchedulerStatus struct {
	Running    bool
	FetchJobID cron.EntryID
	ProcJobID  cron.EntryID
	NextFetch  *time.Time
	NextProc   *time.Time
}

func timePtr(t time.Time) *time.Time {
	return &t
}