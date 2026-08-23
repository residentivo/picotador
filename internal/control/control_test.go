package control

import (
	"testing"
	"time"
)

func TestProcessState(t *testing.T) {
	now := time.Now()
	state := ProcessState{
		Name:       "fetcher",
		Status:     "running",
		StopMode:   "immediate",
		LastRun:    &now,
		NextRun:    timePtr(now.Add(time.Hour)),
		Processed:  50,
		Failed:     2,
		Error:      "",
	}
	
	if state.Name != "fetcher" {
		t.Errorf("Name = %s, want fetcher", state.Name)
	}
	if state.Status != "running" {
		t.Errorf("Status = %s, want running", state.Status)
	}
	if state.StopMode != "immediate" {
		t.Errorf("StopMode = %s, want immediate", state.StopMode)
	}
	if state.Processed != 50 {
		t.Errorf("Processed = %d, want 50", state.Processed)
	}
	if state.Failed != 2 {
		t.Errorf("Failed = %d, want 2", state.Failed)
	}
}

func TestStopRequest(t *testing.T) {
	req := StopRequest{
		Mode: "drain",
	}
	
	if req.Mode != "drain" {
		t.Errorf("Mode = %s, want drain", req.Mode)
	}
}

func TestConfig(t *testing.T) {
	cfg := &Config{
		Port:           8080,
		VerboseLogging: true,
	}
	
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}
	if !cfg.VerboseLogging {
		t.Errorf("VerboseLogging = false, want true")
	}
}

func TestTimePtr(t *testing.T) {
	now := time.Now()
	ptr := timePtr(now)
	
	if ptr == nil {
		t.Errorf("timePtr returned nil")
	}
	if *ptr != now {
		t.Errorf("timePtr returned wrong time: got %v, want %v", *ptr, now)
	}
}