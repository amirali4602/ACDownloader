package recording

import (
	"encoding/json"
	"errors"
	"testing"
)

func validProcessingCorrelation() EvidenceCorrelation {
	return EvidenceCorrelation{
		SchemaVersion: EvidenceCorrelationSchemaVersion,
		XML:           []XMLTimeObservation{},
		Media:         []MediaTimeObservation{},
		Relationships: []EvidenceRelationship{},
		Unclassified:  []UnclassifiedObservation{},
	}
}

func validInspection() MediaInspection {
	return MediaInspection{SchemaVersion: MediaInspectionSchemaVersion}
}

func TestBuildProcessingPlanStrategyTable(t *testing.T) {
	tests := []struct {
		name         string
		assets       []Asset
		inspected    []InspectedMediaAsset
		wantStatus   ProcessingPlanStatus
		wantStrategy ProcessingStrategy
		wantSelected []string
		wantReason   ProcessingReasonCode
	}{
		{
			name: "single MP4",
			assets: []Asset{
				{Path: "media/lecture.mp4", Kind: AssetCanonicalMedia, SizeBytes: 1200},
			},
			inspected: []InspectedMediaAsset{
				{SourcePath: "media/lecture.mp4", Inspection: validInspection()},
			},
			wantStatus:   ProcessingPlanValidationRequired,
			wantStrategy: ProcessingStrategyValidateMP4,
			wantSelected: []string{"media/lecture.mp4"},
			wantReason:   ProcessingReasonSingleMP4Candidate,
		},
		{
			name: "multiple MP4 candidates remain ambiguous",
			assets: []Asset{
				{Path: "a.mp4", Kind: AssetCanonicalMedia, SizeBytes: 900},
				{Path: "z.mp4", Kind: AssetCanonicalMedia, SizeBytes: 3000},
			},
			inspected: []InspectedMediaAsset{
				{SourcePath: "z.mp4", Inspection: validInspection()},
				{SourcePath: "a.mp4", Inspection: validInspection()},
			},
			wantStatus: ProcessingPlanAmbiguousCandidates,
			wantReason: ProcessingReasonMultipleMP4Candidates,
		},
		{
			name: "FLV and F4V only are blocked",
			assets: []Asset{
				{Path: "raw/camera.flv", Kind: AssetMediaSegment, SizeBytes: 900},
				{Path: "raw/screen.f4v", Kind: AssetMediaSegment, SizeBytes: 3000},
			},
			inspected: []InspectedMediaAsset{
				{SourcePath: "raw/screen.f4v", Inspection: validInspection()},
				{SourcePath: "raw/camera.flv", Inspection: validInspection()},
			},
			wantStatus: ProcessingPlanReconstructionBlocked,
			wantReason: ProcessingReasonSegmentOrderUnknown,
		},
		{
			name: "one MP4 plus segments selects only MP4 for validation",
			assets: []Asset{
				{Path: "raw/camera.flv", Kind: AssetMediaSegment, SizeBytes: 900},
				{Path: "lecture.mp4", Kind: AssetCanonicalMedia, SizeBytes: 3000},
			},
			inspected: []InspectedMediaAsset{
				{SourcePath: "raw/camera.flv", Inspection: validInspection()},
				{SourcePath: "lecture.mp4", Inspection: validInspection()},
			},
			wantStatus:   ProcessingPlanValidationRequired,
			wantStrategy: ProcessingStrategyValidateMP4,
			wantSelected: []string{"lecture.mp4"},
			wantReason:   ProcessingReasonSingleMP4Candidate,
		},
		{
			name: "no media candidates",
			assets: []Asset{
				{Path: "transcript.txt", Kind: AssetTranscript, SizeBytes: 30},
				{Path: "title.xml", Kind: AssetAdobeConnectXML, SizeBytes: 40},
			},
			wantStatus: ProcessingPlanNoMedia,
			wantReason: ProcessingReasonNoMediaCandidates,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manifest := Manifest{
				SchemaVersion: ManifestSchemaVersion,
				Assets:        test.assets,
			}
			plan, err := BuildProcessingPlan(
				manifest,
				test.inspected,
				validProcessingCorrelation(),
			)
			if err != nil {
				t.Fatalf("BuildProcessingPlan() error = %v", err)
			}
			if plan.Status != test.wantStatus || plan.Strategy != test.wantStrategy {
				t.Fatalf(
					"status/strategy = %q/%q, want %q/%q",
					plan.Status, plan.Strategy, test.wantStatus, test.wantStrategy,
				)
			}
			if len(plan.SelectedInputPaths) != len(test.wantSelected) {
				t.Fatalf(
					"selected paths = %v, want %v",
					plan.SelectedInputPaths, test.wantSelected,
				)
			}
			for i := range test.wantSelected {
				if plan.SelectedInputPaths[i] != test.wantSelected[i] {
					t.Fatalf(
						"selected paths = %v, want %v",
						plan.SelectedInputPaths, test.wantSelected,
					)
				}
			}
			foundReason := false
			for _, reason := range plan.Reasons {
				if reason.Code == test.wantReason {
					foundReason = true
				}
			}
			if !foundReason {
				t.Fatalf("missing reason %q in %+v", test.wantReason, plan.Reasons)
			}
			if test.wantStatus == ProcessingPlanValidationRequired &&
				len(plan.RequiredValidations) != 4 {
				t.Fatalf("required validations = %v", plan.RequiredValidations)
			}
			if test.wantStatus == ProcessingPlanReconstructionBlocked {
				for _, code := range []ProcessingReasonCode{
					ProcessingReasonSegmentOrderUnknown,
					ProcessingReasonSegmentClockMappingUnknown,
					ProcessingReasonStreamSynchronizationUnknown,
					ProcessingReasonReconstructionNotImplemented,
				} {
					found := false
					for _, reason := range plan.Reasons {
						if reason.Code == code {
							found = true
						}
					}
					if !found {
						t.Errorf("missing blocked reason %q", code)
					}
				}
			}
		})
	}
}

func TestBuildProcessingPlanRequiresInspectionForEveryMediaCandidate(t *testing.T) {
	manifest := Manifest{
		SchemaVersion: ManifestSchemaVersion,
		Assets: []Asset{
			{Path: "a.mp4", Kind: AssetCanonicalMedia, SizeBytes: 1},
			{Path: "b.flv", Kind: AssetMediaSegment, SizeBytes: 1},
		},
	}
	_, err := BuildProcessingPlan(
		manifest,
		[]InspectedMediaAsset{
			{SourcePath: "a.mp4", Inspection: validInspection()},
		},
		validProcessingCorrelation(),
	)
	if !errors.Is(err, ErrProcessingPlanMissingInspection) {
		t.Fatalf("error = %v, want missing inspection", err)
	}
}

func TestBuildProcessingPlanRejectsInvalidSchemasAndProvenance(t *testing.T) {
	manifest := Manifest{
		SchemaVersion: ManifestSchemaVersion,
		Assets: []Asset{
			{Path: "lecture.mp4", Kind: AssetCanonicalMedia, SizeBytes: 1},
		},
	}
	inspection := []InspectedMediaAsset{
		{SourcePath: "lecture.mp4", Inspection: validInspection()},
	}
	correlation := validProcessingCorrelation()
	tests := []struct {
		name        string
		manifest    Manifest
		inspected   []InspectedMediaAsset
		correlation EvidenceCorrelation
		want        error
	}{
		{
			name:        "manifest schema",
			manifest:    Manifest{SchemaVersion: 999},
			correlation: correlation,
			want:        ErrProcessingPlanManifestSchema,
		},
		{
			name:        "correlation schema",
			manifest:    manifest,
			inspected:   inspection,
			correlation: EvidenceCorrelation{SchemaVersion: 999},
			want:        ErrProcessingPlanCorrelationSchema,
		},
		{
			name:     "inspection schema",
			manifest: manifest,
			inspected: []InspectedMediaAsset{
				{SourcePath: "lecture.mp4", Inspection: MediaInspection{SchemaVersion: 999}},
			},
			correlation: correlation,
			want:        ErrProcessingPlanMediaSchema,
		},
		{
			name: "unsafe manifest path",
			manifest: Manifest{
				SchemaVersion: ManifestSchemaVersion,
				Assets: []Asset{
					{Path: "../lecture.mp4", Kind: AssetCanonicalMedia},
				},
			},
			correlation: correlation,
			want:        ErrProcessingPlanInvalidProvenance,
		},
		{
			name: "canonical media extension mismatch",
			manifest: Manifest{
				SchemaVersion: ManifestSchemaVersion,
				Assets: []Asset{
					{Path: "lecture.flv", Kind: AssetCanonicalMedia},
				},
			},
			correlation: correlation,
			want:        ErrProcessingPlanInvalidProvenance,
		},
		{
			name: "duplicate manifest path",
			manifest: Manifest{
				SchemaVersion: ManifestSchemaVersion,
				Assets: []Asset{
					{Path: "lecture.mp4", Kind: AssetCanonicalMedia},
					{Path: "lecture.mp4", Kind: AssetCanonicalMedia},
				},
			},
			correlation: correlation,
			want:        ErrProcessingPlanInvalidProvenance,
		},
		{
			name:     "inspection path mismatch",
			manifest: manifest,
			inspected: []InspectedMediaAsset{
				{SourcePath: "other.mp4", Inspection: validInspection()},
			},
			correlation: correlation,
			want:        ErrProcessingPlanInvalidProvenance,
		},
		{
			name:     "duplicate inspection",
			manifest: manifest,
			inspected: []InspectedMediaAsset{
				{SourcePath: "lecture.mp4", Inspection: validInspection()},
				{SourcePath: "lecture.mp4", Inspection: validInspection()},
			},
			correlation: correlation,
			want:        ErrProcessingPlanInvalidProvenance,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := BuildProcessingPlan(test.manifest, test.inspected, test.correlation)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestBuildProcessingPlanRejectsCorrelationReferencesOutsideManifest(t *testing.T) {
	manifest := Manifest{
		SchemaVersion: ManifestSchemaVersion,
		Assets: []Asset{
			{Path: "lecture.mp4", Kind: AssetCanonicalMedia, SizeBytes: 1},
			{Path: "indexstream.xml", Kind: AssetAdobeConnectXML, SizeBytes: 1},
		},
	}
	inspected := []InspectedMediaAsset{
		{SourcePath: "lecture.mp4", Inspection: validInspection()},
	}
	correlation := validProcessingCorrelation()
	correlation.XML = []XMLTimeObservation{
		{
			SourcePath:  "missing.xml",
			Ordinal:     0,
			FieldPath:   "Message@time",
			RawValue:    "1000",
			Unit:        "unspecified",
			ClockDomain: "unknown",
		},
	}
	_, err := BuildProcessingPlan(manifest, inspected, correlation)
	if !errors.Is(err, ErrProcessingPlanInvalidProvenance) {
		t.Fatalf("error = %v, want invalid provenance", err)
	}
}

func TestBuildProcessingPlanKeepsSegmentedMediaBlockedWithUnresolvedCorrelation(t *testing.T) {
	manifest := Manifest{
		SchemaVersion: ManifestSchemaVersion,
		Assets: []Asset{
			{Path: "indexstream.xml", Kind: AssetAdobeConnectXML, SizeBytes: 1},
			{Path: "raw/camera.flv", Kind: AssetMediaSegment, SizeBytes: 100},
		},
	}
	inspected := []InspectedMediaAsset{
		{SourcePath: "raw/camera.flv", Inspection: validInspection()},
	}
	correlation := validProcessingCorrelation()
	correlation.XML = []XMLTimeObservation{
		{
			SourcePath:  "indexstream.xml",
			Ordinal:     0,
			FieldPath:   "Message@time",
			RawValue:    "0",
			Unit:        "unspecified",
			ClockDomain: "unknown",
		},
	}
	correlation.Media = []MediaTimeObservation{
		{
			SourcePath:  "raw/camera.flv",
			FieldPath:   "stream.start_time_seconds",
			RawValue:    "0.0",
			Unit:        "seconds",
			ClockDomain: "unknown",
		},
	}
	correlation.Relationships = []EvidenceRelationship{
		{
			XMLObservationIndex:   0,
			MediaObservationIndex: 0,
			Status:                CorrelationUnresolvedClockUnit,
			Reason:                "shared clock is not established",
		},
	}
	plan, err := BuildProcessingPlan(manifest, inspected, correlation)
	if err != nil {
		t.Fatalf("BuildProcessingPlan() error = %v", err)
	}
	if plan.Status != ProcessingPlanReconstructionBlocked {
		t.Fatalf("status = %q", plan.Status)
	}
	found := false
	for _, reason := range plan.Reasons {
		if reason.Code == ProcessingReasonUnresolvedClockRelationship {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing unresolved-clock reason: %+v", plan.Reasons)
	}
}

func TestBuildProcessingPlanDeterministicAcrossInputOrder(t *testing.T) {
	assets := []Asset{
		{Path: "z.flv", Kind: AssetMediaSegment, SizeBytes: 3},
		{Path: "a.flv", Kind: AssetMediaSegment, SizeBytes: 2},
	}
	inspected := []InspectedMediaAsset{
		{SourcePath: "z.flv", Inspection: validInspection()},
		{SourcePath: "a.flv", Inspection: validInspection()},
	}
	first, err := BuildProcessingPlan(
		Manifest{SchemaVersion: ManifestSchemaVersion, Assets: assets},
		inspected,
		validProcessingCorrelation(),
	)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildProcessingPlan(
		Manifest{
			SchemaVersion: ManifestSchemaVersion,
			Assets:        []Asset{assets[1], assets[0]},
		},
		[]InspectedMediaAsset{inspected[1], inspected[0]},
		validProcessingCorrelation(),
	)
	if err != nil {
		t.Fatal(err)
	}
	one, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	two, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(one) != string(two) {
		t.Fatalf("plans differ:\n%s\n%s", one, two)
	}
}


func TestBuildProcessingPlanPreservesEvidenceReferences(t *testing.T) {
	manifest := Manifest{
		SchemaVersion: ManifestSchemaVersion,
		Assets: []Asset{
			{Path: "lecture.mp4", Kind: AssetCanonicalMedia, SizeBytes: 1200},
			{Path: "indexstream.xml", Kind: AssetAdobeConnectXML, SizeBytes: 80},
		},
	}
	inspected := []InspectedMediaAsset{
		{SourcePath: "lecture.mp4", Inspection: validInspection()},
	}
	correlation := validProcessingCorrelation()
	correlation.XML = []XMLTimeObservation{
		{
			SourcePath: "indexstream.xml", Ordinal: 0,
			FieldPath: "Message@time", RawValue: "0",
			Unit: "unspecified", ClockDomain: "unknown",
		},
	}
	correlation.Media = []MediaTimeObservation{
		{
			SourcePath: "lecture.mp4", FieldPath: "format.start_time_seconds",
			RawValue: "0.0", Unit: "seconds", ClockDomain: "unknown",
		},
	}
	correlation.Unclassified = []UnclassifiedObservation{
		{
			SourcePath: "indexstream.xml", Ordinal: 1,
			FieldPath: "Message/Number", RawValue: "0.0",
			Reason: "semantics are not established",
		},
	}
	correlation.Relationships = []EvidenceRelationship{
		{
			XMLObservationIndex: 0, MediaObservationIndex: 0,
			Status: CorrelationUnresolvedClockUnit,
			Reason: "the clock relationship is unknown",
		},
	}

	plan, err := BuildProcessingPlan(manifest, inspected, correlation)
	if err != nil {
		t.Fatalf("BuildProcessingPlan() error = %v", err)
	}
	if plan.EvidenceCorrelationSchemaVersion != EvidenceCorrelationSchemaVersion {
		t.Fatalf("correlation schema version = %d", plan.EvidenceCorrelationSchemaVersion)
	}
	if len(plan.EvidenceReferences) != 4 {
		t.Fatalf("evidence references = %+v", plan.EvidenceReferences)
	}
	wantKinds := []string{
		"xml_observation",
		"media_observation",
		"unclassified_observation",
		"relationship",
	}
	for i, want := range wantKinds {
		if plan.EvidenceReferences[i].Kind != want || plan.EvidenceReferences[i].Index != 0 {
			t.Errorf("evidence reference %d = %+v, want kind %q index 0", i, plan.EvidenceReferences[i], want)
		}
	}
	if plan.EvidenceReferences[0].SourcePath != "indexstream.xml" ||
		plan.EvidenceReferences[1].SourcePath != "lecture.mp4" ||
		plan.EvidenceReferences[2].SourcePath != "indexstream.xml" {
		t.Fatalf("source provenance not preserved: %+v", plan.EvidenceReferences)
	}
}
