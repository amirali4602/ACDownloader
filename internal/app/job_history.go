package app

import (
	"context"
	"errors"
	"sort"

	"github.com/amirali4602/ACDownloader/internal/jobs"
)

// JobHistoryStore is the read-only persistence contract used by job history queries.
type JobHistoryStore interface {
	List(context.Context) ([]jobs.Job, error)
	Load(context.Context, string) (jobs.Job, error)
}

// JobHistoryService exposes read-only access to persisted job records.
type JobHistoryService struct {
	store JobHistoryStore
}

// NewJobHistoryService creates a read-only service for persisted job records.
func NewJobHistoryService(store JobHistoryStore) (*JobHistoryService, error) {
	if store == nil {
		return nil, errors.New("job history store is required")
	}
	return &JobHistoryService{store: store}, nil
}

// List returns jobs newest-first, with IDs as a deterministic tie-breaker.
func (s *JobHistoryService) List(ctx context.Context) ([]jobs.Job, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("job history service is not initialized")
	}
	if ctx == nil {
		return nil, errors.New("job history context is required")
	}
	items, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items, nil
}

// Get loads one job by its stable ID.
func (s *JobHistoryService) Get(ctx context.Context, id string) (jobs.Job, error) {
	if s == nil || s.store == nil {
		return jobs.Job{}, errors.New("job history service is not initialized")
	}
	if ctx == nil {
		return jobs.Job{}, errors.New("job history context is required")
	}
	return s.store.Load(ctx, id)
}
