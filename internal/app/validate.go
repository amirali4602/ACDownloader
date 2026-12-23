package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/amirali4602/ACDownloader/internal/media"
	"github.com/amirali4602/ACDownloader/internal/recording"
)

const ValidationReportSchemaVersion = 1

type ValidationDiagnostic struct {
	SourcePath string `json:"source_path,omitempty"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Reason     string `json:"reason,omitempty"`
}

type ValidationReport struct {
	SchemaVersion int                       `json:"schema_version"`
	CandidatePath string                    `json:"candidate_path,omitempty"`
	Plan          *recording.ProcessingPlan `json:"processing_plan,omitempty"`
	Validation    *media.OutputValidation   `json:"validation,omitempty"`
	Diagnostics   []ValidationDiagnostic    `json:"diagnostics"`
}
type ValidateRequest struct {
	Directory     string
	CandidatePath string
	FFprobe       recording.FFprobeOptions
	Expectation   media.OutputExpectation
}

type ValidateService struct {
	inspect *InspectService
}

func NewValidateService() *ValidateService {
	return &ValidateService{inspect: NewInspectService()}
}

// Validate checks an existing MP4 only when the current inspection plan
// authorizes exactly that single candidate. It never writes to the recording.
func (s *ValidateService) Validate(ctx context.Context, request ValidateRequest) (ValidationReport, error) {
	if s == nil || request.Directory == "" || request.CandidatePath == "" {
		return ValidationReport{}, errors.New("recording directory and candidate path are required")
	}
	if ctx == nil {
		return ValidationReport{}, errors.New("validation context is required")
	}
	if err := validateExpectation(request.Expectation); err != nil {
		return ValidationReport{}, err
	}
	report := ValidationReport{
		SchemaVersion: ValidationReportSchemaVersion,
		Diagnostics:   make([]ValidationDiagnostic, 0),
	}
	relativeCandidate, candidateErr := normalizeCandidatePath(request.CandidatePath)
	if candidateErr != nil {
		return withValidationDiagnostic(report, ValidationDiagnostic{
			Code:    "unsafe_candidate_path",
			Message: "The candidate path must be a safe path relative to the recording directory.",
		})
	}
	report.CandidatePath = relativeCandidate
	if _, pathErr := resolveRegularCandidate(request.Directory, relativeCandidate); pathErr != nil {
		return withValidationDiagnostic(report, ValidationDiagnostic{
			SourcePath: relativeCandidate,
			Code:       "unsafe_candidate_path",
			Message:    "The candidate is missing, non-regular, a symlink, or outside the recording directory.",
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
		return ValidationReport{}, err
	}
	if inspection.Plan != nil {
		report.Plan = inspection.Plan
	}
	for _, diagnostic := range inspection.Diagnostics {
		report.Diagnostics = append(report.Diagnostics, ValidationDiagnostic{
			SourcePath: diagnostic.SourcePath,
			Code:       diagnostic.Code,
			Message:    diagnostic.Message,
		})
	}
	if len(inspection.Diagnostics) != 0 || inspection.Plan == nil {
		report.Diagnostics = append(report.Diagnostics, ValidationDiagnostic{
			SourcePath: report.CandidatePath,
			Code:       "inspection_incomplete",
			Message:    "The recording inspection is incomplete; validation is blocked.",
		})
		return report, nil
	}
	if report.Plan.Status != recording.ProcessingPlanValidationRequired ||
		report.Plan.Strategy != recording.ProcessingStrategyValidateMP4 ||
		len(report.Plan.SelectedInputPaths) != 1 {
		report.Diagnostics = append(report.Diagnostics, ValidationDiagnostic{
			SourcePath: report.CandidatePath,
			Code:       "candidate_not_authorized",
			Message:    "The processing plan does not authorize validation of one unambiguous MP4 candidate.",
		})
		return report, nil
	}
	selected := report.Plan.SelectedInputPaths[0]
	if relativeCandidate != selected {
		report.Diagnostics = append(report.Diagnostics, ValidationDiagnostic{
			SourcePath: report.CandidatePath,
			Code:       "candidate_mismatch",
			Message:    "The requested candidate does not match the single candidate selected by the current processing plan.",
		})
		return report, nil
	}
	fullPath, pathErr := resolveRegularCandidate(request.Directory, relativeCandidate)
	if pathErr != nil {
		return withValidationDiagnostic(report, ValidationDiagnostic{
			SourcePath: selected,
			Code:       "unsafe_candidate_path",
			Message:    "The selected candidate is missing, non-regular, a symlink, or outside the recording directory.",
		})
	}
	if err := ctx.Err(); err != nil {
		return ValidationReport{}, err
	}
	validation, validationErr := media.ValidateOutput(ctx, fullPath, request.FFprobe, request.Expectation)
	if validationErr != nil {
		if errors.Is(validationErr, context.Canceled) || errors.Is(validationErr, context.DeadlineExceeded) {
			return ValidationReport{}, validationErr
		}
		diagnostic := ValidationDiagnostic{
			SourcePath: selected,
			Code:       "media_validation_failed",
			Message:    "The media candidate did not satisfy the requested validation checks.",
		}
		var reason *media.ValidationError
		if errors.As(validationErr, &reason) {
			diagnostic.Reason = string(reason.Reason)
		} else if errors.Is(validationErr, recording.ErrFFprobeNotFound) {
			diagnostic.Code = "ffprobe_not_found"
			diagnostic.Message = "FFprobe executable was not found; install FFmpeg or configure its path."
		} else {
			diagnostic.Reason = "ffprobe_inspection_failed"
		}
		report.Diagnostics = append(report.Diagnostics, diagnostic)
		return report, nil
	}
	report.Validation = &validation
	sort.Slice(report.Diagnostics, func(i, j int) bool {
		if report.Diagnostics[i].SourcePath != report.Diagnostics[j].SourcePath {
			return report.Diagnostics[i].SourcePath < report.Diagnostics[j].SourcePath
		}
		return report.Diagnostics[i].Code < report.Diagnostics[j].Code
	})
	return report, nil
}

func validateExpectation(expected media.OutputExpectation) error {
	container := strings.ToLower(strings.TrimSpace(expected.Container))
	if container != "mp4" {
		return errors.New("an explicit supported container expectation is required")
	}
	if len(expected.StreamCounts) == 0 {
		return errors.New("at least one explicit stream-count expectation is required")
	}
	total := 0
	for kind, count := range expected.StreamCounts {
		switch kind {
		case "video", "audio", "subtitle", "data", "attachment":
		default:
			return errors.New("unsupported stream type expectation")
		}
		if count < 0 {
			return errors.New("stream-count expectations cannot be negative")
		}
		total += count
	}
	if total == 0 || expected.MinDuration < 0 || expected.MaxDuration < 0 ||
		(expected.MinDuration > 0 && expected.MaxDuration > 0 && expected.MaxDuration < expected.MinDuration) {
		return errors.New("invalid duration or empty stream-count expectations")
	}
	return nil
}

func normalizeCandidatePath(relative string) (string, error) {
	if strings.TrimSpace(relative) == "" {
		return "", errors.New("candidate path is required")
	}
	local := filepath.FromSlash(relative)
	if filepath.IsAbs(local) || filepath.VolumeName(local) != "" {
		return "", errors.New("candidate path must be relative")
	}
	clean := filepath.Clean(local)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("candidate path escapes recording root")
	}
	return filepath.ToSlash(clean), nil
}

func resolveRegularCandidate(root, relative string) (string, error) {
	cleanRelative, err := normalizeCandidatePath(relative)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(filepath.FromSlash(cleanRelative))
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rootInfo, err := os.Lstat(rootAbs)
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("recording root is not a real directory")
	}
	current := rootAbs
	parts := strings.Split(clean, string(filepath.Separator))
	for index, part := range parts {
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if statErr != nil || info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("candidate path contains a symlink or missing component")
		}
		if index < len(parts)-1 && !info.IsDir() {
			return "", errors.New("candidate parent is not a directory")
		}
		if index == len(parts)-1 && !info.Mode().IsRegular() {
			return "", errors.New("candidate is not a regular file")
		}
	}
	relativeCheck, err := filepath.Rel(rootAbs, current)
	if err != nil || relativeCheck == ".." || strings.HasPrefix(relativeCheck, ".."+string(filepath.Separator)) {
		return "", errors.New("candidate path escapes recording root")
	}
	return current, nil
}

func withValidationDiagnostic(report ValidationReport, diagnostic ValidationDiagnostic) (ValidationReport, error) {
	report.Diagnostics = append(report.Diagnostics, diagnostic)
	return report, nil
}
