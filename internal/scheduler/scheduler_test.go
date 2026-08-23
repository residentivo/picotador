package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestSchedulerStatus(t *testing.T) {
	status := &SchedulerStatus{
		Running:    true,
		FetchJobID: 1,
		ProcJobID:  2,
		NextFetch:  timePtr(time.Now().Add(time.Hour)),
		NextProc:   timePtr(time.Now().Add(2 * time.Hour)),
	}
	
	if !status.Running {
		t.Errorf("Running = false, want true")
	}
	if status.FetchJobID != 1 {
		t.Errorf("FetchJobID = %d, want 1", status.FetchJobID)
	}
	if status.ProcJobID != 2 {
		t.Errorf("ProcJobID = %d, want 2", status.ProcJobID)
	}
	if status.NextFetch == nil {
		t.Errorf("NextFetch = nil, want not nil")
	}
	if status.NextProc == nil {
		t.Errorf("NextProc = nil, want not nil")
	}
}

func TestProcessStatus(t *testing.T) {
	now := time.Now()
	status := &ProcessStatus{
		Name:      "fetcher",
		Status:    "running",
		StopMode:  "immediate",
		LastRun:   &now,
		NextRun:   timePtr(now.Add(time.Hour)),
		Processed: 100,
		Failed:    5,
		Error:     "",
	}
	
	if status.Name != "fetcher" {
		t.Errorf("Name = %s, want fetcher", status.Name)
	}
	if status.Status != "running" {
		t.Errorf("Status = %s, want running", status.Status)
	}
	if status.StopMode != "immediate" {
		t.Errorf("StopMode = %s, want immediate", status.StopMode)
	}
	if status.Processed != 100 {
		t.Errorf("Processed = %d, want 100", status.Processed)
	}
	if status.Failed != 5 {
		t.Errorf("Failed = %d, want 5", status.Failed)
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