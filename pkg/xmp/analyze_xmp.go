package xmp

import (
	"fmt"
	"os"
	"strings"

	jis "github.com/dsoprea/go-jpeg-image-structure/v2"
)

type XMPData struct {
	HasXMP  bool
	Fields  map[string]string
	Creator string
	Rights  string
	Subject string
	Title   string
	RawXMP  string
}

func AnalyzeXMP(filePath string) (*XMPData, error) {
	data := &XMPData{
		HasXMP: false,
		Fields: make(map[string]string),
	}

	// Only support JPEG files for now
	if !isJPEG(filePath) {
		return data, nil
	}

	jmp := jis.NewJpegMediaParser()
	intfc, err := jmp.ParseFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JPEG file: %w", err)
	}

	sl := intfc.(*jis.SegmentList)
	segments := sl.Segments()

	for _, segment := range segments {
		if segment.IsXmp() {
			data.HasXMP = true

			// Get raw XMP data
			xmpData := segment.Data
			data.RawXMP = string(xmpData)

			// Parse common XMP fields
			parseXMPFields(data, string(xmpData))
			break
		}
	}

	return data, nil
}

func parseXMPFields(data *XMPData, xmpContent string) {
	// Debug: print raw XMP for analysis (comment out for production)
	// fmt.Printf("DEBUG: Raw XMP content length: %d\n", len(xmpContent))

	// Enhanced field extraction - look for more patterns
	fields := map[string]*string{
		"dc:creator":                &data.Creator,
		"dc:rights":                 &data.Rights,
		"dc:subject":                &data.Subject,
		"dc:title":                  &data.Title,
		"xmp:CreatorTool":           nil,
		"xmp:creatertool":           nil, // case variations
		"photoshop:AuthorsPosition": nil,
		"photoshop:Credit":          nil,
		"photoshop:Source":          nil,
		"xmpMM:DocumentID":          nil,
		"xmpMM:InstanceID":          nil,
		"xmpMM:OriginalDocumentID":  nil,
	}

	// Also try attribute-style parsing: creator_tool="value"
	attributeFields := []string{
		"creator_tool", "document_id", "instance_id", "original_document_id",
		"CreatorTool", "DocumentID", "InstanceID", "OriginalDocumentID",
	}

	for field, target := range fields {
		if value := extractXMPField(xmpContent, field); value != "" {
			if target != nil {
				*target = value
			}
			data.Fields[field] = value
		}
	}

	// Try attribute-style extraction
	for _, field := range attributeFields {
		if value := extractXMPAttribute(xmpContent, field); value != "" {
			data.Fields[field] = value
		}
	}

	// fmt.Printf("DEBUG: Extracted %d XMP fields\n", len(data.Fields))
}

func extractXMPField(content, field string) string {
	// Simple extraction - could be enhanced with proper XML parsing
	// Look for patterns like <dc:creator>value</dc:creator>
	startTag := "<" + field + ">"
	endTag := "</" + field + ">"

	start := findString(content, startTag)
	if start == -1 {
		return ""
	}
	start += len(startTag)

	end := findString(content[start:], endTag)
	if end == -1 {
		return ""
	}

	return content[start : start+end]
}

func extractXMPAttribute(content, field string) string {
	// Look for attribute-style: field="value" or field='value'
	patterns := []string{
		field + `="`,
		field + `='`,
		strings.ToLower(field) + `="`,
		strings.ToLower(field) + `='`,
	}

	for _, pattern := range patterns {
		start := strings.Index(content, pattern)
		if start == -1 {
			continue
		}
		start += len(pattern)

		// Find closing quote
		quote := pattern[len(pattern)-1:]
		end := strings.Index(content[start:], quote)
		if end == -1 {
			continue
		}

		return content[start : start+end]
	}
	return ""
}

func findString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func isJPEG(filePath string) bool {
	file, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer file.Close()

	header := make([]byte, 3)
	n, err := file.Read(header)
	if err != nil || n < 3 {
		return false
	}

	return header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF
}
