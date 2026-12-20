package recording

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readEvidenceFixture(t *testing.T, relative string) []byte {
	t.Helper()
	fullPath := filepath.Join("..", "downloader", "testdata", filepath.FromSlash(relative))
	data, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("read fixture %q: %v", relative, err)
	}
	return data
}

func TestParseXMLEvidenceIndexStreamFixture(t *testing.T) {
	evidence, err := ParseXMLEvidence("raw/indexstream.xml", readEvidenceFixture(t, "lecture1/indexstream.xml"))
	if err != nil {
		t.Fatalf("ParseXMLEvidence() error = %v", err)
	}
	if evidence.Kind != XMLEvidenceIndexStream || evidence.SchemaVersion != XMLEvidenceSchemaVersion {
		t.Fatalf("unexpected evidence identity: %+v", evidence)
	}
	if evidence.Header.Signature != "FLV" || evidence.Header.Version != "1" ||
		evidence.Header.Flag != "data" || evidence.Header.DataPos != "9" {
		t.Fatalf("unexpected header: %+v", evidence.Header)
	}
	if len(evidence.Records) != 2 {
		t.Fatalf("record count = %d, want 2", len(evidence.Records))
	}
	first := evidence.Records[0]
	if first.SourcePath != "raw/indexstream.xml" {
		t.Fatalf("record source path = %q", first.SourcePath)
	}
	if first.Method != "onMetaData" || len(first.Attendees) != 5 {
		t.Fatalf("metadata record = %+v", first)
	}
	if first.Attendees[0].AnonymousName != "User1" ||
		first.Attendees[0].FullName != "Tech Jane Doe" ||
		first.Attendees[0].FirstName != "Jane" ||
		first.Attendees[0].LastName != "Doe" ||
		len(first.Attendees[0].ProductIDs) != 1 ||
		first.Attendees[0].ProductIDs[0] != "3" {
		t.Fatalf("first attendee = %+v", first.Attendees[0])
	}
	second := evidence.Records[1]
	if second.Method != "playEvent" || second.TimeAttributeRaw != "100" ||
		second.TimeAttributeUnit != "unspecified" || second.StringValue != "__start__" ||
		second.NumberValue != "0.0" {
		t.Fatalf("play event = %+v", second)
	}
}

func TestParseXMLEvidenceTranscriptFixturesPreservesDistinctEventShapes(t *testing.T) {
	t.Run("lecture1 includes cycle and chat records", func(t *testing.T) {
		evidence, err := ParseXMLEvidence(
			"transcriptstream.xml",
			readEvidenceFixture(t, "lecture1/transcriptstream.xml"),
		)
		if err != nil {
			t.Fatalf("ParseXMLEvidence() error = %v", err)
		}
		if len(evidence.Records) != 5 {
			t.Fatalf("record count = %d, want 5", len(evidence.Records))
		}
		cycle := evidence.Records[0].Transcript
		if cycle == nil || cycle.Format != "cycle" ||
			cycle.Message != "[Tech  Jane Doe] has joined the stage." {
			t.Fatalf("first transcript record = %+v", cycle)
		}
		chat := evidence.Records[2]
		if chat.Transcript == nil || chat.Transcript.Format != "chat" ||
			chat.Transcript.IconType != "chat" ||
			chat.Transcript.Label != "Hello all" ||
			chat.Transcript.Name != "Ashley Cooper" ||
			chat.Transcript.PayloadTimeRaw != "10000" ||
			chat.Transcript.PayloadTimeUnit != "unspecified" {
			t.Fatalf("chat record = %+v", chat)
		}
		if chat.TimeAttributeRaw != "10000" || chat.TimeAttributeUnit != "unspecified" {
			t.Fatalf("chat message timestamp attribute = %+v", chat)
		}
	})

	t.Run("lecture5 cycle record has a separate speaker field", func(t *testing.T) {
		evidence, err := ParseXMLEvidence(
			"transcriptstream.xml",
			readEvidenceFixture(t, "lecture5/transcriptstream.xml"),
		)
		if err != nil {
			t.Fatalf("ParseXMLEvidence() error = %v", err)
		}
		if len(evidence.Records) != 3 {
			t.Fatalf("record count = %d, want 3", len(evidence.Records))
		}
		last := evidence.Records[2].Transcript
		if last == nil || last.Format != "cycle" ||
			last.Message != "Good morning everyone" || last.Speaker != "Emma Wilson" {
			t.Fatalf("speaker-bearing transcript record = %+v", last)
		}
	})
}

func TestParseXMLEvidenceTitleFixturesKeepsRichTextOpaque(t *testing.T) {
	for _, fixture := range []struct {
		path string
		name string
	}{
		{path: "lecture1/fttitle2.xml", name: "fttitle2.xml"},
		{path: "lecture2/fttitle0.xml", name: "fttitle0.xml"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			evidence, err := ParseXMLEvidence(fixture.name, readEvidenceFixture(t, fixture.path))
			if err != nil {
				t.Fatalf("ParseXMLEvidence() error = %v", err)
			}
			if evidence.Kind != XMLEvidenceTitle || len(evidence.Records) != 1 {
				t.Fatalf("unexpected title evidence: %+v", evidence)
			}
			value := evidence.Records[0].TitleRichText
			if !strings.Contains(value, "Module:") || !strings.Contains(value, "Lecturer:") ||
				!strings.Contains(value, "<TEXTFORMAT") {
				t.Fatalf("rich-text payload was not retained verbatim: %q", value)
			}
		})
	}
}

func TestParseXMLEvidenceFileShareFixture(t *testing.T) {
	evidence, err := ParseXMLEvidence("ftfileshare10.xml", readEvidenceFixture(t, "lecture1/ftfileshare10.xml"))
	if err != nil {
		t.Fatalf("ParseXMLEvidence() error = %v", err)
	}
	if len(evidence.Records) != 2 {
		t.Fatalf("record count = %d, want 2", len(evidence.Records))
	}
	first := evidence.Records[0]
	if first.TimeAttributeRaw != "120000" || first.TimeAttributeUnit != "unspecified" {
		t.Fatalf("file-share time should remain raw: %+v", first)
	}
	if first.SharedFile == nil || first.SharedFile.Path != "/content/shared/materials/testing_guide.pdf" ||
		first.SharedFile.Name != "testing_guide.pdf" ||
		first.SharedFile.SizeRaw != "1048576" ||
		first.SharedFile.UserName != "Jane Doe" {
		t.Fatalf("first shared file = %+v", first.SharedFile)
	}
	if evidence.Records[1].SharedFile == nil ||
		evidence.Records[1].SharedFile.Name != "sample_code.zip" {
		t.Fatalf("second shared file = %+v", evidence.Records[1].SharedFile)
	}
}

func TestParseXMLEvidenceResourcePodUsesSyntheticDownloaderFixtureShape(t *testing.T) {
	xmlData := []byte(`<root>
<Message><Array><Object>
  <code><![CDATA[change]]></code>
  <newValue>
    <downloadUrl><![CDATA[/system/download?download-url=/_a7/upload/source/&name=Topic.pdf&session=private-secret]]></downloadUrl>
    <encodedName><![CDATA[Topic.pdf]]></encodedName>
    <name><![CDATA[Topic.pdf]]></name>
    <playbackFileName><![CDATA[/system/download?download-url=/_a7/p123/output/&name=Topic.pdf]]></playbackFileName>
    <resourceType><![CDATA[file]]></resourceType>
    <size><![CDATA[675335]]></size>
  </newValue>
</Object></Array></Message>
<Message><Array><Object>
  <newValue>
    <name><![CDATA[Library]]></name>
    <resourceType><![CDATA[link]]></resourceType>
    <url><![CDATA[https://example.test/library?token=private-secret]]></url>
  </newValue>
</Object></Array></Message>
<Message><Array><Object>
  <newValue>
    <Number><![CDATA[1]]></Number>
    <String><![CDATA[Feedback]]></String>
    <String><![CDATA[https://example.test/feedback?access_token=another-secret]]></String>
    <String><![CDATA[link]]></String>
  </newValue>
</Object></Array></Message>
</root>`)
	evidence, err := ParseXMLEvidence("ftresource7.xml", xmlData)
	if err != nil {
		t.Fatalf("ParseXMLEvidence() error = %v", err)
	}
	if evidence.Kind != XMLEvidenceResource || len(evidence.Records) != 3 {
		t.Fatalf("unexpected resource evidence: %+v", evidence)
	}
	file := evidence.Records[0].Resources
	if len(file) != 1 || file[0].Name != "Topic.pdf" ||
		file[0].Type != "file" || file[0].SizeRaw != "675335" ||
		file[0].EncodedName != "Topic.pdf" {
		t.Fatalf("file resource = %+v", file)
	}
	link := evidence.Records[1].Resources
	if len(link) != 1 || link[0].Name != "Library" || link[0].Type != "link" {
		t.Fatalf("link resource = %+v", link)
	}
	legacyLink := evidence.Records[2].Resources
	if len(legacyLink) != 1 || legacyLink[0].Name != "Feedback" ||
		legacyLink[0].Type != "link" {
		t.Fatalf("legacy string-array web link = %+v", legacyLink)
	}
	encoded, err := json.Marshal(evidence)
	if err != nil {
		t.Fatalf("marshal evidence: %v", err)
	}
	if strings.Contains(string(encoded), "private-secret") ||
		strings.Contains(string(encoded), "example.test") ||
		strings.Contains(string(encoded), "download-url") {
		t.Fatal("resource URLs or credentials leaked into normalized evidence")
	}
}

func TestParseXMLEvidenceIsDeterministicAndReportsUnknownNamesOnly(t *testing.T) {
	xmlData := []byte(`<root><Message time="7" type="data" privateAttribute="do-not-copy">
<Method>playEvent</Method><Object><String>ok</String><UnknownField>secret-value</UnknownField></Object>
</Message></root>`)
	first, err := ParseXMLEvidence("indexstream.xml", xmlData)
	if err != nil {
		t.Fatalf("first parse: %v", err)
	}
	second, err := ParseXMLEvidence("indexstream.xml", xmlData)
	if err != nil {
		t.Fatalf("second parse: %v", err)
	}
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first: %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal second: %v", err)
	}
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("JSON differs across repeated parses:\n%s\n%s", firstJSON, secondJSON)
	}
	encoded := string(firstJSON)
	for _, forbidden := range []string{"secret-value", "do-not-copy"} {
		if strings.Contains(encoded, forbidden) {
			t.Fatalf("unknown XML data leaked into normalized output: %s", forbidden)
		}
	}
	if len(first.UnsupportedElements) != 1 || first.UnsupportedElements[0] != "root/Message/Object/UnknownField" {
		t.Fatalf("unsupported elements = %#v", first.UnsupportedElements)
	}
	if len(first.UnsupportedAttrs) != 1 || first.UnsupportedAttrs[0] != "Message@privateAttribute" {
		t.Fatalf("unsupported attributes = %#v", first.UnsupportedAttrs)
	}
}

func TestParseXMLEvidenceRedactsSecretQueryValues(t *testing.T) {
	xmlData := []byte(`<root><Message time="1&amp;token=super-secret" type="cycleEntry">
<Method>cycleEntry</Method><Object><CYCLEFORMAT><MSG>link https://example.test/a?session=super-secret&amp;ok=1&amp;access_token=another-secret</MSG></CYCLEFORMAT></Object>
</Message></root>`)
	evidence, err := ParseXMLEvidence("transcriptstream.xml", xmlData)
	if err != nil {
		t.Fatalf("ParseXMLEvidence() error = %v", err)
	}
	encoded, err := json.Marshal(evidence)
	if err != nil {
		t.Fatalf("marshal evidence: %v", err)
	}
	if strings.Contains(string(encoded), "super-secret") ||
		strings.Contains(string(encoded), "another-secret") {
		t.Fatal("secret query value leaked into evidence JSON")
	}
	if !strings.Contains(string(encoded), "[REDACTED]") {
		t.Fatalf("expected redaction marker in %s", encoded)
	}
}

func TestParseXMLEvidenceRejectsMalformedEmptyUnsupportedAndUnsafePaths(t *testing.T) {
	tests := []struct {
		name string
		path string
		data []byte
	}{
		{name: "empty", path: "indexstream.xml", data: nil},
		{name: "malformed", path: "indexstream.xml", data: []byte("<root><Message></root>")},
		{name: "wrong root", path: "indexstream.xml", data: []byte("<recording/>")},
		{name: "unknown XML kind", path: "ftunknown7.xml", data: []byte("<root/>")},
		{name: "absolute path", path: "/tmp/indexstream.xml", data: []byte("<root/>")},
		{name: "windows absolute path", path: `C:\\recordings\\indexstream.xml`, data: []byte("<root/>")},
		{name: "parent traversal", path: "../indexstream.xml", data: []byte("<root/>")},
		{name: "nested traversal", path: "raw/../../indexstream.xml", data: []byte("<root/>")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseXMLEvidence(test.path, test.data); err == nil {
				t.Fatal("ParseXMLEvidence() returned nil error")
			}
		})
	}
}

func TestParseXMLEvidenceHandlesMissingOptionalFieldsAndDuplicateRecords(t *testing.T) {
	xmlData := []byte(`<root>
<Message><Method>cycleEntry</Method><Object><CYCLEFORMAT><MSG>same</MSG></CYCLEFORMAT></Object></Message>
<Message><Method>cycleEntry</Method><Object><CYCLEFORMAT><MSG>same</MSG></CYCLEFORMAT></Object></Message>
</root>`)
	evidence, err := ParseXMLEvidence("transcriptstream.xml", xmlData)
	if err != nil {
		t.Fatalf("ParseXMLEvidence() error = %v", err)
	}
	if len(evidence.Records) != 2 || evidence.Records[0].Ordinal != 0 ||
		evidence.Records[1].Ordinal != 1 {
		t.Fatalf("duplicate records were lost or reordered: %+v", evidence.Records)
	}
	if evidence.Records[0].TimeAttributeUnit != "unspecified" ||
		evidence.Records[0].Transcript.PayloadTimeUnit != "unspecified" {
		t.Fatalf("missing timestamp metadata should remain explicit: %+v", evidence.Records[0])
	}
}

func TestParseXMLEvidenceRejectsOversizedInput(t *testing.T) {
	data := make([]byte, maxXMLEvidenceBytes+1)
	if _, err := ParseXMLEvidence("indexstream.xml", data); err == nil {
		t.Fatal("oversized XML was accepted")
	}
}
