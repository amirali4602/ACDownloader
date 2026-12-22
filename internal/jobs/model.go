package jobs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const SchemaVersion = 1

type Stage string

const (
	StageAcquisition Stage = "acquisition"
	StageProcessing  Stage = "processing"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

var (
	ErrInvalidJob        = errors.New("invalid job")
	ErrInvalidTransition = errors.New("invalid job state transition")
)

type StageState struct {
	Status        Status     `json:"status"`
	Attempts      int        `json:"attempts"`
	LastErrorCode string     `json:"last_error_code,omitempty"`
	RetryAt       *time.Time `json:"retry_at,omitempty"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Job struct {
	SchemaVersion int        `json:"schema_version"`
	ID            string     `json:"id"`
	RecordingURL  string     `json:"recording_url"`
	Name          string     `json:"name"`
	AssetDir      string     `json:"asset_dir,omitempty"`
	OutputPath    string     `json:"output_path,omitempty"`
	Acquisition   StageState `json:"acquisition"`
	Processing    StageState `json:"processing"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func New(recordingURL, name, assetDir, outputPath string, now time.Time) (Job, error) {
	safeURL, err := sanitizeRecordingURL(recordingURL)
	if err != nil {
		return Job{}, fmt.Errorf("%w: recording URL", ErrInvalidJob)
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return Job{}, fmt.Errorf("generate job id: %w", err)
	}
	id := hex.EncodeToString(raw[:])
	pending := StageState{Status: StatusPending, UpdatedAt: now.UTC()}
	job := Job{
		SchemaVersion: SchemaVersion,
		ID:            id,
		RecordingURL:  safeURL,
		Name:          strings.TrimSpace(name),
		AssetDir:      assetDir,
		OutputPath:    outputPath,
		Acquisition:   pending,
		Processing:    pending,
		CreatedAt:     now.UTC(),
		UpdatedAt:     now.UTC(),
	}
	if job.Name == "" {
		job.Name = id
	}
	if err := job.Validate(); err != nil {
		return Job{}, err
	}
	return job, nil
}

func sanitizeRecordingURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path == "" {
		return "", ErrInvalidJob
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func (j *Job) Validate() error {
	if j == nil {
		return ErrInvalidJob
	}
	if j.SchemaVersion != SchemaVersion || !validID(j.ID) || strings.TrimSpace(j.Name) == "" {
		return fmt.Errorf("%w: schema, id or name", ErrInvalidJob)
	}
	safe, err := sanitizeRecordingURL(j.RecordingURL)
	if err != nil || safe != j.RecordingURL {
		return fmt.Errorf("%w: unsafe recording URL", ErrInvalidJob)
	}
	if !validStageState(j.Acquisition) || !validStageState(j.Processing) {
		return fmt.Errorf("%w: stage state", ErrInvalidJob)
	}
	if j.Processing.Status != StatusPending && j.Acquisition.Status != StatusSucceeded {
		return fmt.Errorf("%w: processing cannot precede successful acquisition", ErrInvalidJob)
	}
	if j.CreatedAt.IsZero() || j.UpdatedAt.IsZero() {
		return fmt.Errorf("%w: timestamps", ErrInvalidJob)
	}
	return nil
}

func validStageState(s StageState) bool {
	switch s.Status {
	case StatusPending, StatusRunning, StatusSucceeded, StatusFailed, StatusCancelled:
	default:
		return false
	}
	if s.Attempts < 0 || len(s.LastErrorCode) > 64 || s.UpdatedAt.IsZero() {
		return false
	}
	for _, r := range s.LastErrorCode {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

func (j *Job) Transition(stage Stage, next Status, errorCode string, now time.Time) error {
	if j == nil {
		return ErrInvalidJob
	}
	var state *StageState
	switch stage {
	case StageAcquisition:
		state = &j.Acquisition
	case StageProcessing:
		state = &j.Processing
	default:
		return ErrInvalidJob
	}
	current := state.Status
	allowed := (current == StatusPending && (next == StatusRunning || next == StatusCancelled)) ||
		(current == StatusRunning && (next == StatusSucceeded || next == StatusFailed || next == StatusCancelled)) ||
		(current == StatusFailed && (next == StatusPending || next == StatusCancelled)) ||
		(current == StatusCancelled && next == StatusPending)
	if !allowed {
		return ErrInvalidTransition
	}
	if next == StatusRunning {
		state.Attempts++
	}
	state.Status = next
	state.UpdatedAt = now.UTC()
	state.RetryAt = nil
	switch next {
	case StatusFailed:
		state.LastErrorCode = strings.TrimSpace(errorCode)
	case StatusPending, StatusSucceeded:
		state.LastErrorCode = ""
	}
	j.UpdatedAt = now.UTC()
	return j.Validate()
}

func (j *Job) Complete() bool {
	return j.Acquisition.Status == StatusSucceeded && j.Processing.Status == StatusSucceeded
}

func (j *Job) stage(stage Stage) *StageState {
	if stage == StageAcquisition {
		return &j.Acquisition
	}
	return &j.Processing
}

func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, r := range id {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
