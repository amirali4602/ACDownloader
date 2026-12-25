package history

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/amirali4602/ACDownloader/internal/jobs"
)

var (
	ErrHistoryUnavailable = errors.New("job history is unavailable")
	ErrJobNotFound        = errors.New("job not found")
)

// Reader is the read-only application service contract used by the desktop adapter.
type Reader interface {
	List(context.Context) ([]jobs.Job, error)
	Get(context.Context, string) (jobs.Job, error)
}

// JobHistoryService exposes a deliberately narrow, read-only view of persisted jobs.
// It never returns recording URLs, local paths, or raw diagnostic strings.
type JobHistoryService struct {
	history Reader
}

func NewService(reader Reader) *JobHistoryService {
	return &JobHistoryService{history: reader}
}

// ListJobs returns safe summaries in the order supplied by the application service.
func (s *JobHistoryService) ListJobs() ([]JobSummary, error) {
	if s == nil || s.history == nil {
		return nil, ErrHistoryUnavailable
	}
	items, err := s.history.List(context.Background())
	if err != nil {
		return nil, ErrHistoryUnavailable
	}
	result := make([]JobSummary, 0, len(items))
	for _, item := range items {
		result = append(result, JobSummary{
			ID:                item.ID, Name:              safeName(item.Name),
			AcquisitionStatus: string(item.Acquisition.Status),
			ProcessingStatus:  string(item.Processing.Status),
			CreatedAt:         item.CreatedAt, UpdatedAt:         item.UpdatedAt,
		})
	}
	return result, nil
}

// GetJob returns safe details for one persisted job.
func (s *JobHistoryService) GetJob(id string) (JobDetails, error) {
	if s == nil || s.history == nil {
		return JobDetails{}, ErrHistoryUnavailable
	}
	item, err := s.history.Get(context.Background(), id)
	if errors.Is(err, jobs.ErrJobNotFound) {
		return JobDetails{}, ErrJobNotFound
	}
	if err != nil {
		return JobDetails{}, ErrHistoryUnavailable
	}
	return JobDetails{
		ID:          item.ID, Name:        safeName(item.Name),
		Acquisition: stageView(item.Acquisition),
		Processing:  stageView(item.Processing),
		CreatedAt:   item.CreatedAt, UpdatedAt:   item.UpdatedAt,
	}, nil
}

type JobSummary struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	AcquisitionStatus string    `json:"acquisitionStatus"`
	ProcessingStatus  string    `json:"processingStatus"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type StageView struct {
	Status    string    `json:"status"`
	Attempts  int       `json:"attempts"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type JobDetails struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Acquisition StageView `json:"acquisition"`
	Processing  StageView `json:"processing"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func stageView(state jobs.StageState) StageView {
	return StageView{Status: string(state.Status), Attempts: state.Attempts, UpdatedAt: state.UpdatedAt}
}

func safeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, "://") || strings.ContainsAny(name, "?#") {
		return "Recording"
	}
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	runes := []rune(name)
	if len(runes) > 120 {
		name = string(runes[:120])
	}
	if strings.TrimSpace(name) == "" {
		return "Recording"
	}
	return name
}
