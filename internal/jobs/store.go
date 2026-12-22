package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var ErrJobNotFound = errors.New("job not found")

type Store struct {
	dir string
	mu sync.Mutex
}

func NewStore(dir string) (*Store, error) {
	if dir == "" { return nil, fmt.Errorf("%w: empty store directory", ErrInvalidJob) }
	if err := os.MkdirAll(dir, 0o700); err != nil { return nil, fmt.Errorf("create job store: %w", err) }
	return &Store{dir: dir}, nil
}

func (s *Store) Save(ctx context.Context, job Job) error {
	if err := ctx.Err(); err != nil { return err }
	if err := job.Validate(); err != nil { return err }
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil { return err }
	data, err := json.Marshal(job)
	if err != nil { return fmt.Errorf("encode job: %w", err) }
	tmp, err := os.CreateTemp(s.dir, ".job-*.tmp")
	if err != nil { return fmt.Errorf("create temporary job file: %w", err) }
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0o600); err != nil { _ = tmp.Close(); return fmt.Errorf("secure temporary job file: %w", err) }
	if _, err := tmp.Write(data); err != nil { _ = tmp.Close(); return fmt.Errorf("write job: %w", err) }
	if err := tmp.Sync(); err != nil { _ = tmp.Close(); return fmt.Errorf("sync job: %w", err) }
	if err := tmp.Close(); err != nil { return fmt.Errorf("close job: %w", err) }
	if err := ctx.Err(); err != nil { return err }
	if err := replaceFile(tmpPath, s.path(job.ID)); err != nil { return fmt.Errorf("publish job: %w", err) }
	return nil
}

func (s *Store) Load(ctx context.Context, id string) (Job, error) {
	if err := ctx.Err(); err != nil { return Job{}, err }
	if !validID(id) { return Job{}, ErrInvalidJob }
	s.mu.Lock()
	defer s.mu.Unlock()
	path := s.path(id)
	info, statErr := os.Lstat(path)
	if errors.Is(statErr, os.ErrNotExist) { return Job{}, ErrJobNotFound }
	if statErr != nil { return Job{}, fmt.Errorf("stat job: %w", statErr) }
	if !info.Mode().IsRegular() { return Job{}, fmt.Errorf("validate stored job: %w", ErrInvalidJob) }
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) { return Job{}, ErrJobNotFound }
	if err != nil { return Job{}, fmt.Errorf("read job: %w", err) }
	var job Job
	if err := json.Unmarshal(data, &job); err != nil { return Job{}, fmt.Errorf("decode job: %w", ErrInvalidJob) }
	if err := job.Validate(); err != nil || job.ID != id {
		return Job{}, fmt.Errorf("validate stored job: %w", ErrInvalidJob)
	}
	return job, nil
}

func (s *Store) List(ctx context.Context) ([]Job, error) {
	if err := ctx.Err(); err != nil { return nil, err }
	s.mu.Lock()
	defer s.mu.Unlock()
	paths, err := filepath.Glob(filepath.Join(s.dir, "*.json"))
	if err != nil { return nil, fmt.Errorf("list jobs: %w", err) }
	jobs := make([]Job, 0, len(paths))
	for _, path := range paths {
		if err := ctx.Err(); err != nil { return nil, err }
		info, statErr := os.Lstat(path)
		if statErr != nil { return nil, fmt.Errorf("stat stored job: %w", statErr) }
		if !info.Mode().IsRegular() { return nil, fmt.Errorf("validate stored job: %w", ErrInvalidJob) }
		data, err := os.ReadFile(path)
		if err != nil { return nil, fmt.Errorf("read stored job: %w", err) }
		var job Job
		if err := json.Unmarshal(data, &job); err != nil { return nil, fmt.Errorf("decode stored job: %w", ErrInvalidJob) }
		if err := job.Validate(); err != nil { return nil, fmt.Errorf("validate stored job: %w", ErrInvalidJob) }
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (s *Store) path(id string) string { return filepath.Join(s.dir, id+".json") }

func validID(id string) bool {
	if len(id) != 32 { return false }
	for _, r := range id {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) { return false }
	}
	return true
}
