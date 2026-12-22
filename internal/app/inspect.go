package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"

	"github.com/amirali4602/ACDownloader/internal/recording"
)

const InspectionReportSchemaVersion = 1

type InspectionDiagnostic struct {
	SourcePath string `json:"source_path,omitempty"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

type InspectionReport struct {
	SchemaVersion int                             `json:"schema_version"`
	Manifest      recording.Manifest              `json:"manifest"`
	XMLEvidence   []recording.XMLEvidence         `json:"xml_evidence"`
	Media         []recording.InspectedMediaAsset `json:"media_inspections"`
	Correlation   recording.EvidenceCorrelation   `json:"evidence_correlation"`
	Plan          *recording.ProcessingPlan       `json:"processing_plan,omitempty"`
	Diagnostics   []InspectionDiagnostic          `json:"diagnostics"`
}

type InspectRequest struct {
	Directory string
	FFprobe   recording.FFprobeOptions
}

type InspectService struct{}

func NewInspectService() *InspectService { return &InspectService{} }

// Inspect performs a read-only inspection of local recording assets. Per-file
// failures are represented as stable diagnostics; raw process output and
// arbitrary metadata contents are never copied into the report.
func (s *InspectService) Inspect(ctx context.Context, request InspectRequest) (InspectionReport, error) {
	if s == nil || request.Directory == "" {
		return InspectionReport{}, errors.New("recording directory is required")
	}
	if ctx == nil {
		return InspectionReport{}, errors.New("inspection context is required")
	}
	manifest, err := recording.InspectDirectory(request.Directory)
	if err != nil {
		return InspectionReport{}, errors.New("recording directory could not be inspected")
	}
	report := InspectionReport{
		SchemaVersion: InspectionReportSchemaVersion,
		Manifest:      manifest,
		XMLEvidence:   make([]recording.XMLEvidence, 0),
		Media:         make([]recording.InspectedMediaAsset, 0),
		Correlation: recording.EvidenceCorrelation{
			SchemaVersion: recording.EvidenceCorrelationSchemaVersion,
			XML:           make([]recording.XMLTimeObservation, 0),
			Media:         make([]recording.MediaTimeObservation, 0),
			Relationships: make([]recording.EvidenceRelationship, 0),
			Unclassified:  make([]recording.UnclassifiedObservation, 0),
		},
		Diagnostics: make([]InspectionDiagnostic, 0),
	}
	root, err := filepath.Abs(request.Directory)
	if err != nil {
		return InspectionReport{}, errors.New("recording directory path is invalid")
	}

	for _, asset := range manifest.Assets {
		if err := ctx.Err(); err != nil {
			return InspectionReport{}, err
		}
		fullPath := filepath.Join(root, filepath.FromSlash(asset.Path))
		switch asset.Kind {
		case recording.AssetAdobeConnectXML:
			if asset.SizeBytes > 16<<20 {
				report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
					SourcePath: asset.Path, Code: "xml_size_limit",
					Message: "XML evidence file exceeds the parser size limit.",
				})
				continue
			}
			fileInfo, statErr := os.Lstat(fullPath)
			if statErr != nil || !fileInfo.Mode().IsRegular() {
				report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
					SourcePath: asset.Path, Code: "xml_read_failed",
					Message: "XML evidence file is unavailable or is not a regular file.",
				})
				continue
			}
			data, readErr := os.ReadFile(fullPath)
			if readErr != nil {
				report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
					SourcePath: asset.Path, Code: "xml_read_failed",
					Message: "XML evidence file could not be read.",
				})
				continue
			}
			evidence, parseErr := recording.ParseXMLEvidence(asset.Path, data)
			if parseErr != nil {
				report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
					SourcePath: asset.Path, Code: "xml_parse_failed",
					Message: "XML evidence file is malformed or uses an unsupported structure.",
				})
				continue
			}
			report.XMLEvidence = append(report.XMLEvidence, evidence)
		case recording.AssetCanonicalMedia, recording.AssetMediaSegment:
			inspection, probeErr := recording.InspectMedia(ctx, fullPath, request.FFprobe)
			if probeErr != nil {
				code := "ffprobe_failed"
				message := "Media file could not be inspected by FFprobe."
				if errors.Is(probeErr, recording.ErrFFprobeNotFound) {
					code, message = "ffprobe_not_found", "FFprobe executable was not found; install FFmpeg or configure its path."
				} else if errors.Is(probeErr, context.Canceled) || errors.Is(probeErr, context.DeadlineExceeded) {
					return InspectionReport{}, probeErr
				}
				report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
					SourcePath: asset.Path, Code: code, Message: message,
				})
				continue
			}
			report.Media = append(report.Media, recording.InspectedMediaAsset{
				SourcePath: asset.Path, Inspection: inspection,
			})
		}
	}

	sort.Slice(report.XMLEvidence, func(i, j int) bool {
		return report.XMLEvidence[i].SourcePath < report.XMLEvidence[j].SourcePath
	})
	sort.Slice(report.Media, func(i, j int) bool {
		return report.Media[i].SourcePath < report.Media[j].SourcePath
	})
	report.Correlation = buildCorrelation(report.XMLEvidence, report.Media)

	planIncomplete := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Code == "xml_size_limit" ||
			diagnostic.Code == "xml_read_failed" ||
			diagnostic.Code == "xml_parse_failed" {
			planIncomplete = true
			break
		}
	}
	if planIncomplete {
		report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
			Code:    "processing_plan_incomplete_evidence",
			Message: "The processing plan is omitted because one or more recognized XML evidence files could not be parsed.",
		})
	} else {
		plan, planErr := recording.BuildProcessingPlan(manifest, report.Media, report.Correlation)
		if planErr != nil {
			report.Diagnostics = append(report.Diagnostics, InspectionDiagnostic{
				Code:    "processing_plan_unavailable",
				Message: "A processing plan could not be built because one or more required " +
					"inspections or evidence records are unavailable.",
			})
		} else {
			report.Plan = &plan
		}
	}
	sort.Slice(report.Diagnostics, func(i, j int) bool {
		if report.Diagnostics[i].SourcePath != report.Diagnostics[j].SourcePath {
			return report.Diagnostics[i].SourcePath < report.Diagnostics[j].SourcePath
		}
		return report.Diagnostics[i].Code < report.Diagnostics[j].Code
	})
	return report, nil
}

func buildCorrelation(
	xmlEvidence []recording.XMLEvidence,
	media []recording.InspectedMediaAsset,
) recording.EvidenceCorrelation {
	result := recording.EvidenceCorrelation{
		SchemaVersion: recording.EvidenceCorrelationSchemaVersion,
		XML:           make([]recording.XMLTimeObservation, 0),
		Media:         make([]recording.MediaTimeObservation, 0),
		Relationships: make([]recording.EvidenceRelationship, 0),
		Unclassified:  make([]recording.UnclassifiedObservation, 0),
	}
	for index, item := range media {
		part, err := recording.BuildEvidenceCorrelation(xmlEvidence, item.SourcePath, &item.Inspection)
		if err != nil {
			continue
		}
		if index == 0 {
			result.XML = append(result.XML, part.XML...)
			result.Unclassified = append(result.Unclassified, part.Unclassified...)
		}
		mediaOffset := len(result.Media)
		result.Media = append(result.Media, part.Media...)
		for _, relationship := range part.Relationships {
			relationship.MediaObservationIndex += mediaOffset
			result.Relationships = append(result.Relationships, relationship)
		}
	}
	return result
}

func (r InspectionReport) Validate() error {
	if r.SchemaVersion != InspectionReportSchemaVersion {
		return errors.New("unsupported inspection report schema version")
	}
	return nil
}
