package recording

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestBuildEvidenceCorrelationInventoriesAllCheckedInFixtures(t *testing.T) {
	fixtures := []struct {
		path string
		kind XMLEvidenceKind
	}{
		{"lecture1/indexstream.xml", XMLEvidenceIndexStream},
		{"lecture1/transcriptstream.xml", XMLEvidenceTranscriptStream},
		{"lecture1/fttitle2.xml", XMLEvidenceTitle},
		{"lecture1/ftfileshare10.xml", XMLEvidenceFileShare},
		{"lecture2/fttitle0.xml", XMLEvidenceTitle},
		{"lecture5/transcriptstream.xml", XMLEvidenceTranscriptStream},
	}
	documents := make([]XMLEvidence, 0, len(fixtures))
	for _, fixture := range fixtures {
		document, err := ParseXMLEvidence(fixture.path, readEvidenceFixture(t, fixture.path))
		if err != nil {
			t.Fatalf("ParseXMLEvidence(%q): %v", fixture.path, err)
		}
		if document.Kind != fixture.kind {
			t.Fatalf("%s kind = %q, want %q", fixture.path, document.Kind, fixture.kind)
		}
		documents = append(documents, document)
	}
	start := "0.000000"
	media := &MediaInspection{
		SchemaVersion: MediaInspectionSchemaVersion,
		Format:        MediaFormat{StartTimeSeconds: &start},
		Streams:       []MediaStream{{Index: 0, StartTimeSeconds: &start}},
	}
	report, err := BuildEvidenceCorrelation(documents, "raw/lecture.mp4", media)
	if err != nil {
		t.Fatalf("BuildEvidenceCorrelation(): %v", err)
	}
	if report.SchemaVersion != EvidenceCorrelationSchemaVersion {
		t.Fatalf("schema version = %d", report.SchemaVersion)
	}
	if len(report.XML) != 17 {
		t.Fatalf("XML observations = %d, want 17", len(report.XML))
	}
	if len(report.Media) != 2 || len(report.Relationships) != 34 {
		t.Fatalf("media/relationship counts = %d/%d", len(report.Media), len(report.Relationships))
	}
	if len(report.Unclassified) != 1 || report.Unclassified[0].RawValue != "0.0" {
		t.Fatalf("unclassified playEvent number = %+v", report.Unclassified)
	}
	for _, observation := range report.XML {
		if observation.Unit != "unspecified" || observation.ClockDomain != "unknown" {
			t.Fatalf("XML semantics were guessed: %+v", observation)
		}
	}
	for _, relationship := range report.Relationships {
		if relationship.Status != CorrelationUnresolvedClockUnit {
			t.Fatalf("relationship was treated as aligned: %+v", relationship)
		}
	}
	if report.XML[0].SourcePath != "lecture1/ftfileshare10.xml" ||
		report.XML[0].Ordinal != 0 || report.XML[0].RawValue != "120000" {
		t.Fatalf("source provenance/raw value not preserved: %+v", report.XML[0])
	}
	if report.Media[0].RawValue != "0.000000" || report.Media[0].Unit != "seconds" {
		t.Fatalf("media source value not preserved: %+v", report.Media[0])
	}
}

func TestBuildEvidenceCorrelationIsDeterministic(t *testing.T) {
	document, err := ParseXMLEvidence("lecture1/transcriptstream.xml",
		readEvidenceFixture(t, "lecture1/transcriptstream.xml"))
	if err != nil {
		t.Fatal(err)
	}
	start := "0.000000"
	media := &MediaInspection{SchemaVersion: MediaInspectionSchemaVersion,
		Format: MediaFormat{StartTimeSeconds: &start}}
	first, err := BuildEvidenceCorrelation([]XMLEvidence{document}, "raw/media.mp4", media)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildEvidenceCorrelation([]XMLEvidence{document}, "raw/media.mp4", media)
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
		t.Fatalf("JSON differs:\n%s\n%s", one, two)
	}
}

func TestBuildEvidenceCorrelationReportsNoMediaStartCandidate(t *testing.T) {
	document, err := ParseXMLEvidence("lecture1/indexstream.xml",
		readEvidenceFixture(t, "lecture1/indexstream.xml"))
	if err != nil {
		t.Fatal(err)
	}
	report, err := BuildEvidenceCorrelation([]XMLEvidence{document}, "raw/media.mp4",
		&MediaInspection{SchemaVersion: MediaInspectionSchemaVersion})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Media) != 0 || len(report.Relationships) != len(report.XML) {
		t.Fatalf("unexpected report: %+v", report)
	}
	for _, relationship := range report.Relationships {
		if relationship.Status != CorrelationNoCandidate || relationship.MediaObservationIndex != -1 {
			t.Fatalf("relationship = %+v", relationship)
		}
	}
}

func TestBuildEvidenceCorrelationRejectsUnsupportedSchemasAndProvenance(t *testing.T) {
	document, err := ParseXMLEvidence("lecture1/indexstream.xml",
		readEvidenceFixture(t, "lecture1/indexstream.xml"))
	if err != nil {
		t.Fatal(err)
	}
	validMedia := &MediaInspection{SchemaVersion: MediaInspectionSchemaVersion}
	tests := []struct {
		name  string
		docs  []XMLEvidence
		path  string
		media *MediaInspection
		want  error
	}{
		{
			name:  "XML schema",
			docs:  []XMLEvidence{{SchemaVersion: 999, SourcePath: "indexstream.xml"}},
			path:  "raw/media.mp4",
			media: validMedia,
			want:  ErrCorrelationXMLSchemaVersion,
		},
		{
			name:  "media schema",
			docs:  []XMLEvidence{document},
			path:  "raw/media.mp4",
			media: &MediaInspection{SchemaVersion: 999},
			want:  ErrCorrelationMediaSchemaVersion,
		},
		{
			name:  "unsafe media path",
			docs:  []XMLEvidence{document},
			path:  "../media.mp4",
			media: validMedia,
			want:  ErrCorrelationInvalidProvenance,
		},
		{
			name: "record path mismatch",
			docs: []XMLEvidence{{
				SchemaVersion: XMLEvidenceSchemaVersion,
				SourcePath:    "indexstream.xml",
				Records:       []XMLRecord{{SourcePath: "other.xml", Ordinal: 0}},
			}},
			path:  "raw/media.mp4",
			media: validMedia,
			want:  ErrCorrelationInvalidProvenance,
		},
		{
			name: "negative ordinal",
			docs: []XMLEvidence{{
				SchemaVersion: XMLEvidenceSchemaVersion,
				SourcePath:    "indexstream.xml",
				Records:       []XMLRecord{{SourcePath: "indexstream.xml", Ordinal: -1}},
			}},
			path:  "raw/media.mp4",
			media: validMedia,
			want:  ErrCorrelationInvalidProvenance,
		},
		{
			name: "nil media",
			docs: []XMLEvidence{document},
			path: "raw/media.mp4",
			want: ErrCorrelationInvalidInput,
		},
		{
			name:  "no XML",
			path:  "raw/media.mp4",
			media: validMedia,
			want:  ErrCorrelationInvalidInput,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, got := BuildEvidenceCorrelation(test.docs, test.path, test.media)
			if !errors.Is(got, test.want) {
				t.Fatalf("error = %v, want %v", got, test.want)
			}
		})
	}
}

func TestBuildEvidenceCorrelationSortsDocumentsAndMediaStreams(t *testing.T) {
	a, err := ParseXMLEvidence("z/transcriptstream.xml",
		readEvidenceFixture(t, "lecture5/transcriptstream.xml"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseXMLEvidence("a/indexstream.xml",
		readEvidenceFixture(t, "lecture1/indexstream.xml"))
	if err != nil {
		t.Fatal(err)
	}
	zero, one := "0", "1"
	media := &MediaInspection{SchemaVersion: MediaInspectionSchemaVersion,
		Streams: []MediaStream{{Index: 4, StartTimeSeconds: &one}, {Index: 1, StartTimeSeconds: &zero}}}
	report, err := BuildEvidenceCorrelation([]XMLEvidence{a, b}, "raw/lecture.mp4", media)
	if err != nil {
		t.Fatal(err)
	}
	if report.XML[0].SourcePath != "a/indexstream.xml" ||
		report.Media[0].StreamIndex == nil || *report.Media[0].StreamIndex != 1 {
		t.Fatalf("not deterministically ordered: %+v / %+v", report.XML, report.Media)
	}
	for _, relationship := range report.Relationships {
		if relationship.Status != CorrelationUnresolvedClockUnit {
			t.Fatalf("multiple candidate streams must remain unresolved: %+v", relationship)
		}
	}
	if len(report.XML) == 0 {
		t.Fatal("expected XML observations")
	}
}
