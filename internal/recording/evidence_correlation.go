package recording

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

const (
	// EvidenceCorrelationSchemaVersion versions the evidence correlation report.
	EvidenceCorrelationSchemaVersion = 1
)

var (
	ErrCorrelationXMLSchemaVersion   = errors.New("unsupported XML evidence schema version")
	ErrCorrelationMediaSchemaVersion = errors.New("unsupported media inspection schema version")
	ErrCorrelationInvalidProvenance  = errors.New("invalid evidence provenance")
	ErrCorrelationInvalidInput       = errors.New("invalid evidence correlation input")
)

// CorrelationStatus describes the evidentiary state of a proposed relationship.
type CorrelationStatus string

const (
	CorrelationSupportedMatch      CorrelationStatus = "supported_match"
	CorrelationUnresolvedClockUnit CorrelationStatus = "unresolved_clock_or_unit"
	CorrelationConflictingEvidence CorrelationStatus = "conflicting_evidence"
	CorrelationNoCandidate         CorrelationStatus = "no_candidate"
)

// EvidenceCorrelation inventories timestamp-like source observations without
// calculating offsets, normalizing clocks, or aligning media.
type EvidenceCorrelation struct {
	SchemaVersion int                        `json:"schema_version"`
	XML            []XMLTimeObservation      `json:"xml_observations"`
	Media          []MediaTimeObservation    `json:"media_observations"`
	Relationships  []EvidenceRelationship    `json:"relationships"`
	Unclassified   []UnclassifiedObservation `json:"unclassified_observations"`
}

// XMLTimeObservation preserves one raw XML time field and its provenance.
type XMLTimeObservation struct {
	SourcePath  string `json:"source_path"`
	Ordinal     int    `json:"record_ordinal"`
	FieldPath   string `json:"field_path"`
	RawValue    string `json:"raw_value"`
	Unit        string `json:"unit"`
	ClockDomain string `json:"clock_domain"`
}

// MediaTimeObservation preserves a container or stream start-time fact.
type MediaTimeObservation struct {
	SourcePath  string `json:"source_path"`
	FieldPath   string `json:"field_path"`
	StreamIndex *int   `json:"stream_index,omitempty"`
	RawValue    string `json:"raw_value"`
	Unit        string `json:"unit"`
	ClockDomain string `json:"clock_domain"`
}

// EvidenceRelationship records why two observations are or are not related.
type EvidenceRelationship struct {
	XMLObservationIndex   int               `json:"xml_observation_index"`
	MediaObservationIndex int               `json:"media_observation_index"`
	Status                CorrelationStatus `json:"status"`
	Reason                string            `json:"reason"`
}

// UnclassifiedObservation retains a numeric field whose timestamp semantics
// are not established by the checked-in evidence.
type UnclassifiedObservation struct {
	SourcePath string `json:"source_path"`
	Ordinal    int    `json:"record_ordinal"`
	FieldPath  string `json:"field_path"`
	RawValue   string `json:"raw_value"`
	Reason     string `json:"reason"`
}

// BuildEvidenceCorrelation accepts normalized evidence only. mediaSourcePath is
// caller-supplied provenance for the inspected local file; no path is read here.
// XML time fields retain their parser-declared units (currently unspecified).
// FFprobe start times are expressed in seconds, but no shared clock is assumed.
func BuildEvidenceCorrelation(
	xmlEvidence []XMLEvidence,
	mediaSourcePath string,
	media *MediaInspection,
) (EvidenceCorrelation, error) {
	if len(xmlEvidence) == 0 || media == nil {
		return EvidenceCorrelation{}, ErrCorrelationInvalidInput
	}

	normalizedMediaPath, err := normalizeEvidencePath(mediaSourcePath)
	if err != nil {
		return EvidenceCorrelation{}, fmt.Errorf(
			"%w: media source path", ErrCorrelationInvalidProvenance,
		)
	}
	if media.SchemaVersion != MediaInspectionSchemaVersion {
		return EvidenceCorrelation{}, ErrCorrelationMediaSchemaVersion
	}

	result := EvidenceCorrelation{
		SchemaVersion: EvidenceCorrelationSchemaVersion,
		XML:           make([]XMLTimeObservation, 0),
		Media:         make([]MediaTimeObservation, 0),
		Relationships: make([]EvidenceRelationship, 0),
		Unclassified:  make([]UnclassifiedObservation, 0),
	}

	documents := append([]XMLEvidence(nil), xmlEvidence...)
	sort.Slice(documents, func(i, j int) bool {
		return documents[i].SourcePath < documents[j].SourcePath
	})
	for documentIndex, document := range documents {
		if documentIndex > 0 && documents[documentIndex-1].SourcePath == document.SourcePath {
			return EvidenceCorrelation{}, fmt.Errorf(
				"%w: duplicate XML document path", ErrCorrelationInvalidProvenance,
			)
		}
		if document.SchemaVersion != XMLEvidenceSchemaVersion {
			return EvidenceCorrelation{}, ErrCorrelationXMLSchemaVersion
		}

		sourcePath, pathErr := normalizeEvidencePath(document.SourcePath)
		if pathErr != nil || sourcePath != document.SourcePath {
			return EvidenceCorrelation{}, fmt.Errorf(
				"%w: XML document path", ErrCorrelationInvalidProvenance,
			)
		}

		records := append([]XMLRecord(nil), document.Records...)
		sort.Slice(records, func(i, j int) bool {
			return records[i].Ordinal < records[j].Ordinal
		})
		for recordIndex, record := range records {
			if record.Ordinal < 0 ||
				record.SourcePath != document.SourcePath ||
				(recordIndex > 0 && records[recordIndex-1].Ordinal == record.Ordinal) {
				return EvidenceCorrelation{}, ErrCorrelationInvalidProvenance
			}

			if record.TimeAttributeRaw != "" {
				result.XML = append(result.XML, XMLTimeObservation{
					SourcePath:  record.SourcePath,
					Ordinal:     record.Ordinal,
					FieldPath:   "Message@time",
					RawValue:    record.TimeAttributeRaw,
					Unit:        record.TimeAttributeUnit,
					ClockDomain: "unknown",
				})
			}
			if record.Transcript != nil && record.Transcript.PayloadTimeRaw != "" {
				result.XML = append(result.XML, XMLTimeObservation{
					SourcePath:  record.SourcePath,
					Ordinal:     record.Ordinal,
					FieldPath:   "Message/Object/time",
					RawValue:    record.Transcript.PayloadTimeRaw,
					Unit:        record.Transcript.PayloadTimeUnit,
					ClockDomain: "unknown",
				})
			}
			if record.NumberValue != "" {
				result.Unclassified = append(result.Unclassified, UnclassifiedObservation{
					SourcePath: record.SourcePath,
					Ordinal:    record.Ordinal,
					FieldPath:  "Message/Number",
					RawValue:   record.NumberValue,
					Reason:     "The fixture does not establish whether this numeric value is a timestamp, duration, marker, or another value.",
				})
			}
		}
	}

	sort.Slice(result.XML, func(i, j int) bool {
		a, b := result.XML[i], result.XML[j]
		if a.SourcePath != b.SourcePath {
			return a.SourcePath < b.SourcePath
		}
		if a.Ordinal != b.Ordinal {
			return a.Ordinal < b.Ordinal
		}
		return a.FieldPath < b.FieldPath
	})
	sort.Slice(result.Unclassified, func(i, j int) bool {
		a, b := result.Unclassified[i], result.Unclassified[j]
		if a.SourcePath != b.SourcePath {
			return a.SourcePath < b.SourcePath
		}
		if a.Ordinal != b.Ordinal {
			return a.Ordinal < b.Ordinal
		}
		return a.FieldPath < b.FieldPath
	})

	if media.Format.StartTimeSeconds != nil &&
		strings.TrimSpace(*media.Format.StartTimeSeconds) != "" {
		result.Media = append(result.Media, MediaTimeObservation{
			SourcePath:  normalizedMediaPath,
			FieldPath:   "format.start_time_seconds",
			RawValue:    *media.Format.StartTimeSeconds,
			Unit:        "seconds",
			ClockDomain: "unknown",
		})
	}

	streams := append([]MediaStream(nil), media.Streams...)
	sort.Slice(streams, func(i, j int) bool {
		return streams[i].Index < streams[j].Index
	})
	for _, stream := range streams {
		if stream.StartTimeSeconds == nil ||
			strings.TrimSpace(*stream.StartTimeSeconds) == "" {
			continue
		}
		index := stream.Index
		result.Media = append(result.Media, MediaTimeObservation{
			SourcePath:  normalizedMediaPath,
			FieldPath:   "stream.start_time_seconds",
			StreamIndex: &index,
			RawValue:    *stream.StartTimeSeconds,
			Unit:        "seconds",
			ClockDomain: "unknown",
		})
	}

	for xmlIndex := range result.XML {
		if len(result.Media) == 0 {
			result.Relationships = append(result.Relationships, EvidenceRelationship{
				XMLObservationIndex:   xmlIndex,
				MediaObservationIndex: -1,
				Status:                CorrelationNoCandidate,
				Reason:                "The media report contains no container or stream start-time observation to compare.",
			})
			continue
		}
		for mediaIndex := range result.Media {
			result.Relationships = append(result.Relationships, EvidenceRelationship{
				XMLObservationIndex:   xmlIndex,
				MediaObservationIndex: mediaIndex,
				Status:                CorrelationUnresolvedClockUnit,
				Reason:                "XML unit and clock origin are unspecified, and no evidence establishes a shared clock with FFprobe seconds.",
			})
		}
	}

	return result, nil
}
