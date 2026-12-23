package app

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"

	"github.com/amirali4602/ACDownloader/internal/media"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

const PublishReportSchemaVersion = 1

type PublishDiagnostic struct {
	SourcePath string `json:"source_path,omitempty"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Reason     string `json:"reason,omitempty"`
}

type PublishReport struct {
	SchemaVersion    int                       `json:"schema_version"`
	SourcePath       string                    `json:"source_path,omitempty"`
	OutputName       string                    `json:"output_name,omitempty"`
	Plan             *recording.ProcessingPlan `json:"processing_plan,omitempty"`
	SHA256           string                    `json:"sha256,omitempty"`
	SizeBytes        int64                     `json:"size_bytes,omitempty"`
	SourceValidation *media.OutputValidation   `json:"source_validation,omitempty"`
	OutputValidation *media.OutputValidation   `json:"output_validation,omitempty"`
	Diagnostics      []PublishDiagnostic       `json:"diagnostics"`
}

type PublishRequest struct {
	Directory     string
	CandidatePath string
	Destination   string
	FFprobe       recording.FFprobeOptions
	Expectation   media.OutputExpectation
	Overwrite     bool
	MaxBytes      int64
}

type PublishService struct {
	inspect *InspectService
}

func NewPublishService() *PublishService {
	return &PublishService{inspect: NewInspectService()}
}

// PublishMP4 creates a validated byte-for-byte copy of the one MP4 selected by
// the current processing plan. It never transforms or deletes source assets.
func (s *PublishService) PublishMP4(ctx context.Context, request PublishRequest) (PublishReport, error) {
	if s == nil || request.Directory == "" || request.CandidatePath == "" || request.Destination == "" {
		return PublishReport{}, errors.New("recording directory, candidate path and destination are required")
	}
	if ctx == nil {
		return PublishReport{}, errors.New("publication context is required")
	}
	if err := validateExpectation(request.Expectation); err != nil {
		return PublishReport{}, err
	}
	report := PublishReport{
		SchemaVersion: PublishReportSchemaVersion,
		Diagnostics:   make([]PublishDiagnostic, 0),
	}
	candidate, err := normalizeCandidatePath(request.CandidatePath)
	if err != nil {
		return withPublishDiagnostic(report, PublishDiagnostic{
			Code: "unsafe_candidate_path", Message: "The source candidate must be a safe relative path.",
		})
	}
	report.SourcePath = candidate
	if _, err := resolveRegularCandidate(request.Directory, candidate); err != nil {
		return withPublishDiagnostic(report, PublishDiagnostic{
			SourcePath: candidate, Code: "unsafe_candidate_path",
			Message: "The source candidate is missing, non-regular, symlinked or outside the recording directory.",
		})
	}
	if err := ensureDestinationOutsideRoot(request.Directory, request.Destination); err != nil {
		return withPublishDiagnostic(report, PublishDiagnostic{
			SourcePath: candidate, Code: "unsafe_destination",
			Message: "The destination must be outside the recording directory and must not alias the source.",
		})
	}
	inspector := s.inspect
	if inspector == nil {
		inspector = NewInspectService()
	}
	inspection, err := inspector.Inspect(ctx, InspectRequest{
		Directory: request.Directory,
		FFprobe:   request.FFprobe,
	})
	if err != nil {
		return PublishReport{}, err
	}
	if inspection.Plan != nil {
		report.Plan = inspection.Plan
	}
	if len(inspection.Diagnostics) != 0 || inspection.Plan == nil {
		report.Diagnostics = append(report.Diagnostics, PublishDiagnostic{
			SourcePath: candidate, Code: "inspection_incomplete",
			Message: "The recording inspection is incomplete; publication is blocked.",
		})
		return report, nil
	}
	if inspection.Plan.Status != recording.ProcessingPlanValidationRequired ||
		inspection.Plan.Strategy != recording.ProcessingStrategyValidateMP4 ||
		len(inspection.Plan.SelectedInputPaths) != 1 {
		report.Diagnostics = append(report.Diagnostics, PublishDiagnostic{
			SourcePath: candidate, Code: "candidate_not_authorized",
			Message: "The current processing plan does not authorize one unambiguous MP4 candidate.",
		})
		return report, nil
	}
	selected := inspection.Plan.SelectedInputPaths[0]
	if candidate != selected {
		report.Diagnostics = append(report.Diagnostics, PublishDiagnostic{
			SourcePath: candidate, Code: "candidate_mismatch",
			Message: "The requested source does not match the candidate selected by the current processing plan.",
		})
		return report, nil
	}
	source, err := resolveRegularCandidate(request.Directory, selected)
	if err != nil {
		return withPublishDiagnostic(report, PublishDiagnostic{
			SourcePath: selected, Code: "unsafe_candidate_path",
			Message: "The selected source is missing, non-regular, symlinked or outside the recording directory.",
		})
	}
	if err := ctx.Err(); err != nil {
		return PublishReport{}, err
	}
	copyResult, err := media.PublishValidatedCopy(
		ctx, source, request.Destination, request.FFprobe, request.Expectation, request.Overwrite, request.MaxBytes,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return PublishReport{}, err
		}
		diagnostic := PublishDiagnostic{
			SourcePath: selected, Code: "publish_failed",
			Message: "The validated MP4 copy could not be safely published.",
		}
		switch {
		case errors.Is(err, media.ErrDestinationExists):
			diagnostic.Code = "destination_exists"
			diagnostic.Message = "The destination already exists; explicit overwrite is required."
		case errors.Is(err, media.ErrCopyTooLarge):
			diagnostic.Code = "copy_size_limit"
			diagnostic.Message = "The source exceeds the configured publication size limit."
		case errors.Is(err, media.ErrCopySourceChanged):
			diagnostic.Code = "source_changed"
			diagnostic.Message = "The source changed while it was being copied; no output was published."
		case errors.Is(err, media.ErrValidationFailed):
			diagnostic.Code = "media_validation_failed"
			var validationErr *media.ValidationError
			if errors.As(err, &validationErr) {
				diagnostic.Reason = string(validationErr.Reason)
			}
		}
		report.Diagnostics = append(report.Diagnostics, diagnostic)
		return report, nil
	}
	report.OutputName = filepath.Base(request.Destination)
	report.SHA256 = copyResult.SHA256
	report.SizeBytes = copyResult.SizeBytes
	report.SourceValidation = &copyResult.SourceValidation
	report.OutputValidation = &copyResult.OutputValidation
	sort.Slice(report.Diagnostics, func(i, j int) bool {
		if report.Diagnostics[i].SourcePath != report.Diagnostics[j].SourcePath {
			return report.Diagnostics[i].SourcePath < report.Diagnostics[j].SourcePath
		}
		return report.Diagnostics[i].Code < report.Diagnostics[j].Code
	})
	return report, nil
}

func ensureDestinationOutsideRoot(root, destination string) error {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return errors.New("invalid recording root")
	}
	destinationAbs, err := filepath.Abs(destination)
	if err != nil {
		return errors.New("invalid destination")
	}
	relative, err := filepath.Rel(rootAbs, destinationAbs)
	if err != nil || relative == "." || relative == ".." ||
		!strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return errors.New("destination must be outside recording root")
	}
	return nil
}

func withPublishDiagnostic(report PublishReport, diagnostic PublishDiagnostic) (PublishReport, error) {
	report.Diagnostics = append(report.Diagnostics, diagnostic)
	return report, nil
}
