package recording

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
)

const ProcessingPlanSchemaVersion = 1

var (
	ErrProcessingPlanManifestSchema    = errors.New("unsupported recording manifest schema version")
	ErrProcessingPlanCorrelationSchema = errors.New("unsupported evidence correlation schema version")
	ErrProcessingPlanMediaSchema       = errors.New("unsupported media inspection schema version")
	ErrProcessingPlanInvalidInput      = errors.New("invalid processing plan input")
	ErrProcessingPlanInvalidProvenance = errors.New("invalid processing plan provenance")
	ErrProcessingPlanMissingInspection = errors.New("media candidate is missing an inspection report")
	ErrProcessingPlanInvalidEvidence   = errors.New("invalid processing plan evidence")
)

type ProcessingPlanStatus string

const (
	ProcessingPlanValidationRequired    ProcessingPlanStatus = "validation_required"
	ProcessingPlanAmbiguousCandidates   ProcessingPlanStatus = "ambiguous_media_candidates"
	ProcessingPlanReconstructionBlocked ProcessingPlanStatus = "reconstruction_blocked"
	ProcessingPlanNoMedia               ProcessingPlanStatus = "no_media_candidates"
)

type ProcessingStrategy string

const (
	ProcessingStrategyValidateMP4 ProcessingStrategy = "validate_existing_mp4"
)

type ProcessingReasonCode string

const (
	ProcessingReasonSingleMP4Candidate           ProcessingReasonCode = "single_mp4_candidate"
	ProcessingReasonMultipleMP4Candidates        ProcessingReasonCode = "multiple_mp4_candidates"
	ProcessingReasonNoMediaCandidates            ProcessingReasonCode = "no_media_candidates"
	ProcessingReasonSegmentOrderUnknown          ProcessingReasonCode = "segment_order_unknown"
	ProcessingReasonSegmentClockMappingUnknown   ProcessingReasonCode = "segment_clock_mapping_unknown"
	ProcessingReasonStreamSynchronizationUnknown ProcessingReasonCode = "stream_synchronization_unknown"
	ProcessingReasonReconstructionNotImplemented ProcessingReasonCode = "reconstruction_strategy_not_implemented"
	ProcessingReasonUnresolvedClockRelationship  ProcessingReasonCode = "unresolved_clock_relationship"
)

type ProcessingValidation string

const (
	ProcessingValidationContainerReadable ProcessingValidation = "container_readable"
	ProcessingValidationNonZeroDuration   ProcessingValidation = "non_zero_duration"
	ProcessingValidationExpectedStreams   ProcessingValidation = "expected_streams_present"
	ProcessingValidationOutputIntegrity   ProcessingValidation = "output_integrity"
)

type InspectedMediaAsset struct {
	SourcePath string
	Inspection MediaInspection
}

type ProcessingCandidate struct {
	SourcePath string    `json:"source_path"`
	Kind       AssetKind `json:"kind"`
	SizeBytes  int64     `json:"size_bytes"`
}

type ProcessingPlanReason struct {
	Code       ProcessingReasonCode `json:"code"`
	SourcePath string               `json:"source_path,omitempty"`
	Detail     string               `json:"detail"`
}

type ProcessingEvidenceReference struct {
	Kind                string `json:"kind"`
	Index               int    `json:"index"`
	SourcePath          string `json:"source_path,omitempty"`
	XMLObservationIndex int    `json:"xml_observation_index,omitempty"`
	MediaObservationIndex int  `json:"media_observation_index,omitempty"`
}

type ProcessingPlan struct {
	SchemaVersion                  int                         `json:"schema_version"`
	EvidenceCorrelationSchemaVersion int                       `json:"evidence_correlation_schema_version"`
	Status                         ProcessingPlanStatus        `json:"status"`
	Strategy                       ProcessingStrategy           `json:"strategy,omitempty"`
	Candidates                     []ProcessingCandidate        `json:"candidates"`
	SelectedInputPaths             []string                     `json:"selected_input_paths"`
	RequiredValidations            []ProcessingValidation       `json:"required_validations"`
	EvidenceReferences             []ProcessingEvidenceReference `json:"evidence_references"`
	Reasons                        []ProcessingPlanReason       `json:"reasons"`
}

// BuildProcessingPlan makes a deterministic, evidence-only processing decision.
// It never reads or writes files and never invokes FFmpeg/FFprobe. Inspection
// reports and correlation evidence must already have been produced by callers.
func BuildProcessingPlan(
	manifest Manifest,
	inspected []InspectedMediaAsset,
	correlation EvidenceCorrelation,
) (ProcessingPlan, error) {
	if manifest.SchemaVersion != ManifestSchemaVersion {
		return ProcessingPlan{}, ErrProcessingPlanManifestSchema
	}
	if correlation.SchemaVersion != EvidenceCorrelationSchemaVersion {
		return ProcessingPlan{}, ErrProcessingPlanCorrelationSchema
	}

	assets := make(map[string]Asset, len(manifest.Assets))
	candidates := make([]Asset, 0)
	xmlAssets := make(map[string]struct{})
	for _, asset := range manifest.Assets {
		normalized, err := normalizeEvidencePath(asset.Path)
		if err != nil || normalized != asset.Path || asset.SizeBytes < 0 {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: manifest asset path or size", ErrProcessingPlanInvalidProvenance,
			)
		}
		if _, exists := assets[asset.Path]; exists {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: duplicate manifest asset path", ErrProcessingPlanInvalidProvenance,
			)
		}
		assets[asset.Path] = asset
		switch asset.Kind {
		case AssetCanonicalMedia:
			if strings.ToLower(path.Ext(asset.Path)) != ".mp4" {
				return ProcessingPlan{}, fmt.Errorf(
					"%w: canonical media asset must have an MP4 extension",
					ErrProcessingPlanInvalidProvenance,
				)
			}
			candidates = append(candidates, asset)
		case AssetMediaSegment:
			extension := strings.ToLower(path.Ext(asset.Path))
			if extension != ".flv" && extension != ".f4v" {
				return ProcessingPlan{}, fmt.Errorf(
					"%w: media segment must have an FLV or F4V extension",
					ErrProcessingPlanInvalidProvenance,
				)
			}
			candidates = append(candidates, asset)
		case AssetAdobeConnectXML:
			if strings.ToLower(path.Ext(asset.Path)) != ".xml" {
				return ProcessingPlan{}, fmt.Errorf(
					"%w: XML evidence asset must have an XML extension",
					ErrProcessingPlanInvalidProvenance,
				)
			}
			xmlAssets[asset.Path] = struct{}{}
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Path < candidates[j].Path
	})

	inspections := make(map[string]MediaInspection, len(inspected))
	for _, item := range inspected {
		normalized, err := normalizeEvidencePath(item.SourcePath)
		if err != nil || normalized != item.SourcePath {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: inspection source path", ErrProcessingPlanInvalidProvenance,
			)
		}
		asset, exists := assets[item.SourcePath]
		if !exists || (asset.Kind != AssetCanonicalMedia && asset.Kind != AssetMediaSegment) {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: inspection does not match a media manifest asset",
				ErrProcessingPlanInvalidProvenance,
			)
		}
		if _, exists := inspections[item.SourcePath]; exists {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: duplicate media inspection", ErrProcessingPlanInvalidProvenance,
			)
		}
		if item.Inspection.SchemaVersion != MediaInspectionSchemaVersion {
			return ProcessingPlan{}, ErrProcessingPlanMediaSchema
		}
		inspections[item.SourcePath] = item.Inspection
	}
	for _, asset := range candidates {
		if _, exists := inspections[asset.Path]; !exists {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: %s", ErrProcessingPlanMissingInspection, asset.Path,
			)
		}
	}

	for _, observation := range correlation.XML {
		if _, exists := xmlAssets[observation.SourcePath]; !exists {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: XML observation source is not an XML manifest asset",
				ErrProcessingPlanInvalidProvenance,
			)
		}
		if observation.Ordinal < 0 || strings.TrimSpace(observation.FieldPath) == "" ||
			strings.TrimSpace(observation.RawValue) == "" ||
			strings.TrimSpace(observation.Unit) == "" ||
			strings.TrimSpace(observation.ClockDomain) == "" {
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
	}
	for _, observation := range correlation.Unclassified {
		if _, exists := xmlAssets[observation.SourcePath]; !exists {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: unclassified observation source is not an XML manifest asset",
				ErrProcessingPlanInvalidProvenance,
			)
		}
		if observation.Ordinal < 0 || strings.TrimSpace(observation.FieldPath) == "" ||
			strings.TrimSpace(observation.RawValue) == "" ||
			strings.TrimSpace(observation.Reason) == "" {
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
	}
	for _, observation := range correlation.Media {
		asset, exists := assets[observation.SourcePath]
		if !exists || (asset.Kind != AssetCanonicalMedia && asset.Kind != AssetMediaSegment) {
			return ProcessingPlan{}, fmt.Errorf(
				"%w: media observation source is not a media manifest asset",
				ErrProcessingPlanInvalidProvenance,
			)
		}
		if strings.TrimSpace(observation.FieldPath) == "" ||
			strings.TrimSpace(observation.RawValue) == "" ||
			strings.TrimSpace(observation.Unit) == "" ||
			strings.TrimSpace(observation.ClockDomain) == "" {
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
		if observation.StreamIndex != nil && *observation.StreamIndex < 0 {
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
	}
	for _, relationship := range correlation.Relationships {
		if relationship.XMLObservationIndex < 0 ||
			relationship.XMLObservationIndex >= len(correlation.XML) {
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
		switch relationship.Status {
		case CorrelationNoCandidate:
			if relationship.MediaObservationIndex != -1 {
				return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
			}
		case CorrelationSupportedMatch, CorrelationUnresolvedClockUnit, CorrelationConflictingEvidence:
			if relationship.MediaObservationIndex < 0 ||
				relationship.MediaObservationIndex >= len(correlation.Media) {
				return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
			}
		default:
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
		if strings.TrimSpace(relationship.Reason) == "" {
			return ProcessingPlan{}, ErrProcessingPlanInvalidEvidence
		}
	}

	plan := ProcessingPlan{
		SchemaVersion:                    ProcessingPlanSchemaVersion,
		EvidenceCorrelationSchemaVersion: correlation.SchemaVersion,
		Candidates:                       make([]ProcessingCandidate, 0, len(candidates)),
		SelectedInputPaths:               make([]string, 0),
		RequiredValidations:              make([]ProcessingValidation, 0),
		EvidenceReferences:               make([]ProcessingEvidenceReference, 0),
		Reasons:                          make([]ProcessingPlanReason, 0),
	}
	for index, observation := range correlation.XML {
		plan.EvidenceReferences = append(plan.EvidenceReferences, ProcessingEvidenceReference{
			Kind: "xml_observation", Index: index, SourcePath: observation.SourcePath,
		})
	}
	for index, observation := range correlation.Media {
		plan.EvidenceReferences = append(plan.EvidenceReferences, ProcessingEvidenceReference{
			Kind: "media_observation", Index: index, SourcePath: observation.SourcePath,
		})
	}
	for index, observation := range correlation.Unclassified {
		plan.EvidenceReferences = append(plan.EvidenceReferences, ProcessingEvidenceReference{
			Kind: "unclassified_observation", Index: index, SourcePath: observation.SourcePath,
		})
	}
	for index, relationship := range correlation.Relationships {
		plan.EvidenceReferences = append(plan.EvidenceReferences, ProcessingEvidenceReference{
			Kind: "relationship", Index: index,
			XMLObservationIndex: relationship.XMLObservationIndex,
			MediaObservationIndex: relationship.MediaObservationIndex,
		})
	}
	mp4Candidates := 0
	segmentCandidates := 0
	for _, asset := range candidates {
		plan.Candidates = append(plan.Candidates, ProcessingCandidate{
			SourcePath: asset.Path,
			Kind:       asset.Kind,
			SizeBytes:  asset.SizeBytes,
		})
		switch asset.Kind {
		case AssetCanonicalMedia:
			mp4Candidates++
		case AssetMediaSegment:
			segmentCandidates++
		}
	}

	switch {
	case len(candidates) == 0:
		plan.Status = ProcessingPlanNoMedia
		plan.Reasons = append(plan.Reasons, ProcessingPlanReason{
			Code:   ProcessingReasonNoMediaCandidates,
			Detail: "The manifest contains no recognized MP4, FLV, or F4V media candidates.",
		})
	case mp4Candidates > 1:
		plan.Status = ProcessingPlanAmbiguousCandidates
		plan.Reasons = append(plan.Reasons, ProcessingPlanReason{
			Code: ProcessingReasonMultipleMP4Candidates,
			Detail: "Multiple MP4 candidates exist. No candidate is preferred by filename, size, " +
				"manifest order, duration, or stream metadata.",
		})
	case mp4Candidates == 1:
		plan.Status = ProcessingPlanValidationRequired
		plan.Strategy = ProcessingStrategyValidateMP4
		for _, asset := range candidates {
			if asset.Kind == AssetCanonicalMedia {
				plan.SelectedInputPaths = append(plan.SelectedInputPaths, asset.Path)
				break
			}
		}
		plan.RequiredValidations = []ProcessingValidation{
			ProcessingValidationContainerReadable,
			ProcessingValidationNonZeroDuration,
			ProcessingValidationExpectedStreams,
			ProcessingValidationOutputIntegrity,
		}
		plan.Reasons = append(plan.Reasons, ProcessingPlanReason{
			Code: ProcessingReasonSingleMP4Candidate,
			Detail: "One MP4 candidate is available for non-destructive validation and preservation. " +
				"Its extension and manifest classification do not prove that the file is valid or complete.",
		})
	default:
		plan.Status = ProcessingPlanReconstructionBlocked
		if segmentCandidates > 0 {
			plan.Reasons = append(plan.Reasons,
				ProcessingPlanReason{
					Code: ProcessingReasonSegmentOrderUnknown,
					Detail: "The available evidence does not establish a safe ordering of FLV/F4V segments. " +
						"Filenames and manifest order are not ordering evidence.",
				},
				ProcessingPlanReason{
					Code: ProcessingReasonSegmentClockMappingUnknown,
					Detail: "The XML timestamp units and clock origins are unresolved; " +
						"no segment-to-XML or segment-to-media mapping is established.",
				},
				ProcessingPlanReason{
					Code: ProcessingReasonStreamSynchronizationUnknown,
					Detail: "Stream identity and audio/video synchronization across segments are not established.",
				},
				ProcessingPlanReason{
					Code: ProcessingReasonReconstructionNotImplemented,
					Detail: "No reconstruction strategy is enabled by this planner; retain source assets unchanged.",
				},
			)
		}
	}

	if hasUnresolvedRelationship(correlation) && segmentCandidates > 0 {
		plan.Reasons = append(plan.Reasons, ProcessingPlanReason{
			Code: ProcessingReasonUnresolvedClockRelationship,
			Detail: "Unresolved XML/media clock relationships cannot authorize " +
				"segmented-media reconstruction.",
		})
	}
	sort.Slice(plan.Reasons, func(i, j int) bool {
		if plan.Reasons[i].Code != plan.Reasons[j].Code {
			return plan.Reasons[i].Code < plan.Reasons[j].Code
		}
		return plan.Reasons[i].SourcePath < plan.Reasons[j].SourcePath
	})
	return plan, nil
}

func hasUnresolvedRelationship(correlation EvidenceCorrelation) bool {
	for _, relationship := range correlation.Relationships {
		if relationship.Status != CorrelationSupportedMatch {
			return true
		}
	}
	return len(correlation.Relationships) == 0
}
