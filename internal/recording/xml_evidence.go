package recording

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	// XMLEvidenceSchemaVersion versions the normalized XML evidence JSON format.
	XMLEvidenceSchemaVersion = 1
	maxXMLEvidenceBytes      = 16 << 20
	maxXMLDepth              = 64
	maxXMLNodes              = 100000
)

// ErrUnsupportedXMLKind indicates that the filename does not identify a
// supported, fixture-observed Adobe Connect XML evidence format.
var ErrUnsupportedXMLKind = errors.New("unsupported Adobe Connect XML evidence kind")

var secretQueryValue = regexp.MustCompile(
	`(?i)([?&](?:session(?:id|token)?|breezesession|access[_-]?token|refresh[_-]?token|token|auth(?:orization)?|signature|sig|cookie|api[_-]?key|key|password|credential|secret|policy|expires|awsaccesskeyid|x-amz-[a-z-]+)=)[^&\s"'<>]+`,
)

type XMLEvidenceKind string

const (
	XMLEvidenceIndexStream      XMLEvidenceKind = "indexstream"
	XMLEvidenceTranscriptStream XMLEvidenceKind = "transcriptstream"
	XMLEvidenceTitle            XMLEvidenceKind = "fttitle"
	XMLEvidenceResource         XMLEvidenceKind = "ftresource"
	XMLEvidenceFileShare        XMLEvidenceKind = "ftfileshare"
)

type XMLEvidence struct {
	SchemaVersion       int             `json:"schema_version"`
	SourcePath          string          `json:"source_path"`
	Kind                XMLEvidenceKind `json:"kind"`
	Header              XMLHeader       `json:"header"`
	Records             []XMLRecord     `json:"records"`
	UnsupportedElements []string        `json:"unsupported_elements"`
	UnsupportedAttrs    []string        `json:"unsupported_attributes"`
}

type XMLHeader struct {
	Signature string `json:"signature,omitempty"`
	Version   string `json:"version,omitempty"`
	Flag      string `json:"flag,omitempty"`
	DataPos   string `json:"data_pos,omitempty"`
}

type XMLRecord struct {
	SourcePath        string         `json:"source_path"`
	Ordinal           int            `json:"ordinal"`
	MessageType       string         `json:"message_type,omitempty"`
	TimeAttributeRaw  string         `json:"time_attribute_raw,omitempty"`
	TimeAttributeUnit string         `json:"time_attribute_unit"`
	Method            string         `json:"method,omitempty"`
	Attendees         []XMLAttendee  `json:"attendees,omitempty"`
	Transcript        *XMLTranscript `json:"transcript,omitempty"`
	TitleRichText     string         `json:"title_rich_text,omitempty"`
	SharedFile        *XMLSharedFile `json:"shared_file,omitempty"`
	Resources         []XMLResource  `json:"resources,omitempty"`
	StringValue       string         `json:"string_value,omitempty"`
	NumberValue       string         `json:"number_value,omitempty"`
}

type XMLAttendee struct {
	AnonymousName string   `json:"anonymous_name,omitempty"`
	FullName      string   `json:"full_name,omitempty"`
	FirstName     string   `json:"first_name,omitempty"`
	LastName      string   `json:"last_name,omitempty"`
	ProductIDs    []string `json:"product_ids,omitempty"`
}

type XMLTranscript struct {
	Format          string `json:"format"`
	Message         string `json:"message,omitempty"`
	Speaker         string `json:"speaker,omitempty"`
	IconType        string `json:"icon_type,omitempty"`
	Label           string `json:"label,omitempty"`
	Name            string `json:"name,omitempty"`
	PayloadTimeRaw  string `json:"payload_time_raw,omitempty"`
	PayloadTimeUnit string `json:"payload_time_unit"`
}

type XMLSharedFile struct {
	Path     string `json:"path,omitempty"`
	Name     string `json:"name,omitempty"`
	SizeRaw  string `json:"size_raw,omitempty"`
	UserName string `json:"user_name,omitempty"`
}

type XMLResource struct {
	Name        string `json:"name,omitempty"`
	Type        string `json:"type,omitempty"`
	SizeRaw     string `json:"size_raw,omitempty"`
	EncodedName string `json:"encoded_name,omitempty"`
}

// ParseXMLEvidence parses one fixture-observed Adobe Connect XML file. sourcePath
// must be a relative path from the recording root. Time values remain raw because
// the checked-in fixtures do not establish a universal unit for every time field.
func ParseXMLEvidence(sourcePath string, data []byte) (XMLEvidence, error) {
	normalizedPath, err := normalizeEvidencePath(sourcePath)
	if err != nil {
		return XMLEvidence{}, err
	}
	if len(data) > maxXMLEvidenceBytes {
		return XMLEvidence{}, fmt.Errorf(
			"parse XML evidence %q: file exceeds %d-byte limit",
			normalizedPath,
			maxXMLEvidenceBytes,
		)
	}

	kind, err := evidenceKind(normalizedPath)
	if err != nil {
		return XMLEvidence{}, fmt.Errorf("parse XML evidence %q: %w", normalizedPath, err)
	}

	root, err := decodeEvidenceXML(data)
	if err != nil {
		return XMLEvidence{}, fmt.Errorf("parse XML evidence %q: %w", normalizedPath, err)
	}
	if root.name != "root" {
		return XMLEvidence{}, fmt.Errorf("parse XML evidence %q: expected root element", normalizedPath)
	}

	result := XMLEvidence{
		SchemaVersion:       XMLEvidenceSchemaVersion,
		SourcePath:          normalizedPath,
		Kind:                kind,
		Records:             make([]XMLRecord, 0),
		UnsupportedElements: make([]string, 0),
		UnsupportedAttrs:    make([]string, 0),
	}
	result.Header = XMLHeader{
		Signature: childText(root, "Signature"),
		Version:   childText(root, "Version"),
		Flag:      childText(root, "Flag"),
		DataPos:   childText(root, "DataPos"),
	}

	unsupportedElements := make(map[string]struct{})
	unsupportedAttrs := make(map[string]struct{})
	collectUnsupported(root, "", unsupportedElements, unsupportedAttrs)
	for name := range unsupportedElements {
		result.UnsupportedElements = append(result.UnsupportedElements, name)
	}
	for name := range unsupportedAttrs {
		result.UnsupportedAttrs = append(result.UnsupportedAttrs, name)
	}
	sort.Strings(result.UnsupportedElements)
	sort.Strings(result.UnsupportedAttrs)

	messages := children(root, "Message")
	for i, message := range messages {
		record := XMLRecord{
			SourcePath:        normalizedPath,
			Ordinal:           i,
			MessageType:       safeEvidenceText(attribute(message, "type")),
			TimeAttributeRaw:  safeEvidenceText(attribute(message, "time")),
			TimeAttributeUnit: "unspecified",
			Method:            safeEvidenceText(childText(message, "Method")),
		}
		object := firstChild(message, "Object")
		if kind == XMLEvidenceResource {
			record.Resources = parseResources(message)
		}
		if kind == XMLEvidenceIndexStream {
			record.StringValue = safeEvidenceText(childText(message, "String"))
			record.NumberValue = safeEvidenceText(childText(message, "Number"))
		}
		if object != nil {
			switch kind {
			case XMLEvidenceIndexStream:
				record.Attendees = parseAttendees(firstChild(object, "attendees"))
			case XMLEvidenceTranscriptStream:
				record.Transcript = parseTranscript(object)
			case XMLEvidenceTitle:
				record.TitleRichText = safeEvidenceText(childText(object, "newValue"))
			case XMLEvidenceFileShare:
				record.SharedFile = parseSharedFile(object)
			}
		}
		result.Records = append(result.Records, record)
	}

	return result, nil
}

func normalizeEvidencePath(sourcePath string) (string, error) {
	normalized := strings.ReplaceAll(sourcePath, "\\", "/")
	cleaned := path.Clean(normalized)
	isWindowsDrivePath := len(normalized) >= 2 && normalized[1] == ':' &&
		((normalized[0] >= 'a' && normalized[0] <= 'z') || (normalized[0] >= 'A' && normalized[0] <= 'Z'))
	if sourcePath == "" || cleaned == "." || path.IsAbs(cleaned) ||
		cleaned == ".." || strings.HasPrefix(cleaned, "../") ||
		filepath.IsAbs(sourcePath) || isWindowsDrivePath {
		return "", errors.New("XML evidence source path must be a non-empty relative path")
	}
	return cleaned, nil
}

func evidenceKind(sourcePath string) (XMLEvidenceKind, error) {
	base := strings.ToLower(path.Base(sourcePath))
	switch {
	case base == "indexstream.xml":
		return XMLEvidenceIndexStream, nil
	case base == "transcriptstream.xml":
		return XMLEvidenceTranscriptStream, nil
	case strings.HasPrefix(base, "fttitle") && strings.HasSuffix(base, ".xml"):
		return XMLEvidenceTitle, nil
	case strings.HasPrefix(base, "ftresource") && strings.HasSuffix(base, ".xml"):
		return XMLEvidenceResource, nil
	case strings.HasPrefix(base, "ftfileshare") && strings.HasSuffix(base, ".xml"):
		return XMLEvidenceFileShare, nil
	default:
		return "", ErrUnsupportedXMLKind
	}
}

type xmlEvidenceNode struct {
	name     string
	attrs    map[string]string
	text     strings.Builder
	children []*xmlEvidenceNode
}

func decodeEvidenceXML(data []byte) (*xmlEvidenceNode, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var root *xmlEvidenceNode
	stack := make([]*xmlEvidenceNode, 0, 8)
	nodeCount := 0

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("XML tokenization failed near byte %d", decoder.InputOffset())
		}
		switch value := token.(type) {
		case xml.StartElement:
			nodeCount++
			if nodeCount > maxXMLNodes || len(stack) >= maxXMLDepth {
				return nil, errors.New("XML structure exceeds safety limits")
			}
			node := &xmlEvidenceNode{
				name:  value.Name.Local,
				attrs: make(map[string]string, len(value.Attr)),
			}
			for _, attr := range value.Attr {
				node.attrs[attr.Name.Local] = attr.Value
			}
			if len(stack) == 0 {
				if root != nil {
					return nil, errors.New("multiple root elements")
				}
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write([]byte(value))
			}
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, errors.New("unexpected closing element")
			}
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil || len(stack) != 0 {
		return nil, errors.New("incomplete XML document")
	}
	return root, nil
}

func children(node *xmlEvidenceNode, name string) []*xmlEvidenceNode {
	if node == nil {
		return nil
	}
	result := make([]*xmlEvidenceNode, 0)
	for _, child := range node.children {
		if child.name == name {
			result = append(result, child)
		}
	}
	return result
}

func firstChild(node *xmlEvidenceNode, name string) *xmlEvidenceNode {
	matches := children(node, name)
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

func childText(node *xmlEvidenceNode, name string) string {
	child := firstChild(node, name)
	if child == nil {
		return ""
	}
	return safeEvidenceText(strings.TrimSpace(child.text.String()))
}

func attribute(node *xmlEvidenceNode, name string) string {
	if node == nil {
		return ""
	}
	return node.attrs[name]
}

func parseAttendees(node *xmlEvidenceNode) []XMLAttendee {
	objects := children(node, "Object")
	attendees := make([]XMLAttendee, 0, len(objects))
	for _, object := range objects {
		attendee := XMLAttendee{
			AnonymousName: safeEvidenceText(childText(object, "anonymousName")),
			FullName:      safeEvidenceText(childText(object, "fullName")),
		}
		fields := firstChild(object, "customFields")
		attendee.FirstName = safeEvidenceText(childText(fields, "first-name"))
		attendee.LastName = safeEvidenceText(childText(fields, "last-name"))
		products := firstChild(object, "activeProductNotifIds")
		for _, product := range children(products, "String") {
			value := safeEvidenceText(strings.TrimSpace(product.text.String()))
			if value != "" {
				attendee.ProductIDs = append(attendee.ProductIDs, value)
			}
		}
		attendees = append(attendees, attendee)
	}
	return attendees
}

func parseTranscript(object *xmlEvidenceNode) *XMLTranscript {
	if cycle := firstChild(object, "CYCLEFORMAT"); cycle != nil {
		return &XMLTranscript{
			Format:          "cycle",
			Message:         safeEvidenceText(childText(cycle, "MSG")),
			Speaker:         safeEvidenceText(childText(cycle, "SND")),
			PayloadTimeUnit: "unspecified",
		}
	}
	if firstChild(object, "iconType") != nil || firstChild(object, "label") != nil {
		return &XMLTranscript{
			Format:          "chat",
			IconType:        safeEvidenceText(childText(object, "iconType")),
			Label:           safeEvidenceText(childText(object, "label")),
			Name:            safeEvidenceText(childText(object, "name")),
			PayloadTimeRaw:  safeEvidenceText(childText(object, "time")),
			PayloadTimeUnit: "unspecified",
		}
	}
	return nil
}

func parseResources(message *xmlEvidenceNode) []XMLResource {
	array := firstChild(message, "Array")
	objects := children(array, "Object")
	resources := make([]XMLResource, 0, len(objects))
	for _, object := range objects {
		value := firstChild(object, "newValue")
		if value == nil {
			continue
		}
		resource := XMLResource{
			Name:        safeEvidenceText(childText(value, "name")),
			Type:        safeEvidenceText(childText(value, "resourceType")),
			SizeRaw:     safeEvidenceText(childText(value, "size")),
			EncodedName: safeEvidenceText(childText(value, "encodedName")),
		}
		if resource.Type == "" {
			stringsInValue := children(value, "String")
			if len(stringsInValue) >= 3 &&
				strings.TrimSpace(stringsInValue[2].text.String()) == "link" {
				resource.Name = safeEvidenceText(strings.TrimSpace(stringsInValue[0].text.String()))
				resource.Type = "link"
			}
		}
		if resource.Name != "" || resource.Type != "" {
			resources = append(resources, resource)
		}
	}
	return resources
}

func parseSharedFile(object *xmlEvidenceNode) *XMLSharedFile {
	if firstChild(object, "fileName") == nil && firstChild(object, "filePath") == nil &&
		firstChild(object, "fileSize") == nil {
		return nil
	}
	return &XMLSharedFile{
		Path:     safeEvidenceText(childText(object, "filePath")),
		Name:     safeEvidenceText(childText(object, "fileName")),
		SizeRaw:  safeEvidenceText(childText(object, "fileSize")),
		UserName: safeEvidenceText(childText(object, "userName")),
	}
}

func safeEvidenceText(value string) string {
	return secretQueryValue.ReplaceAllString(value, "$1[REDACTED]")
}

var supportedEvidenceElements = map[string]struct{}{
	"root": {}, "Signature": {}, "Version": {}, "Flag": {}, "DataPos": {},
	"Message": {}, "Method": {}, "Object": {}, "attendees": {},
	"activeProductNotifIds": {}, "String": {}, "anonymousName": {},
	"customFields": {}, "first-name": {}, "last-name": {}, "fullName": {},
	"playEvent": {}, "Number": {}, "CYCLEFORMAT": {}, "MSG": {}, "SND": {},
	"iconType": {}, "label": {}, "name": {}, "time": {}, "newValue": {},
	"filePath": {}, "fileName": {}, "fileSize": {}, "userName": {},
	"Array": {}, "code": {}, "encodedName": {}, "resourceType": {},
	"size": {}, "url": {}, "downloadUrl": {}, "playbackFileName": {},
}

func collectUnsupported(node *xmlEvidenceNode, parent string, elements, attrs map[string]struct{}) {
	if node == nil {
		return
	}
	current := node.name
	if parent != "" {
		current = parent + "/" + node.name
	}
	if _, ok := supportedEvidenceElements[node.name]; !ok {
		elements[current] = struct{}{}
	}
	for name := range node.attrs {
		if node.name == "Message" && (name == "time" || name == "type") {
			continue
		}
		attrs[node.name+"@"+name] = struct{}{}
	}
	for _, child := range node.children {
		collectUnsupported(child, current, elements, attrs)
	}
}
