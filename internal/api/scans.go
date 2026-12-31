package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"codeatlas/internal/application"
	"codeatlas/internal/scanner"
	"codeatlas/internal/storage"
)

type Scan struct {
	ID         string     `json:"id"`
	Root       string     `json:"root"`
	State      string     `json:"state"`
	Phase      string     `json:"phase"`
	Started    time.Time  `json:"started"`
	Finished   *time.Time `json:"finished,omitempty"`
	SnapshotID string     `json:"snapshotId,omitempty"`
	Complete   bool       `json:"complete"`
	Error      string     `json:"error,omitempty"`
}

type job struct {
	Scan
	cancel context.CancelFunc
}

type scans struct {
	mu     sync.Mutex
	jobs   map[string]*job
	store  *storage.Store
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	closed bool
}

func newScans(store *storage.Store) *scans {
	ctx, cancel := context.WithCancel(context.Background())
	return &scans{jobs: map[string]*job{}, store: store, ctx: ctx, cancel: cancel}
}

func (s *scans) start(root string) (Scan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Scan{}, fmt.Errorf("servidor cerrado")
	}
	for _, j := range s.jobs {
		if j.Finished == nil {
			return Scan{}, fmt.Errorf("ya hay un análisis activo")
		}
	}
	if err := s.store.ValidateFor(root); err != nil {
		return Scan{}, err
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return Scan{}, err
	}
	// Keep a bounded history of completed jobs.
	if len(s.jobs) >= 32 {
		var oldest *job
		for _, j := range s.jobs {
			if oldest == nil || j.Started.Before(oldest.Started) {
				oldest = j
			}
		}
		if oldest != nil {
			delete(s.jobs, oldest.ID)
		}
	}
	ctx, cancel := context.WithCancel(s.ctx)
	j := &job{Scan: Scan{ID: hex.EncodeToString(random[:]), Root: root, State: "running", Phase: "queued", Started: time.Now().UTC()}, cancel: cancel}
	s.jobs[j.ID] = j
	initial := j.Scan
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer cancel()
		snap, err := application.CaptureWithProgress(ctx, root, scanner.Options{}, s.store, func(phase string) {
			s.mu.Lock()
			j.Phase = phase
			s.mu.Unlock()
		})
		s.mu.Lock()
		defer s.mu.Unlock()
		now := time.Now().UTC()
		j.Finished = &now
		switch {
		case err == nil:
			j.State, j.Phase, j.SnapshotID, j.Complete = "completed", "done", snap.ID, snap.Graph.Complete
		case errors.Is(err, context.Canceled) || ctx.Err() != nil:
			j.State, j.Phase = "cancelled", "done"
		default:
			j.State, j.Phase, j.Error = "failed", "done", err.Error()
		}
	}()
	return initial, nil
}

func (s *scans) get(id string, cancel bool) (Scan, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return Scan{}, false
	}
	if cancel && j.Finished == nil {
		j.State = "cancelling"
		j.cancel()
	}
	return j.Scan, true
}

func (s *scans) close() {
	s.mu.Lock()
	s.closed = true
	s.cancel()
	s.mu.Unlock()
	s.wg.Wait()
}
