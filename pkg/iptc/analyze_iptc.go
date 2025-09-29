package iptc

import (
	"fmt"
	"os"

	jis "github.com/dsoprea/go-jpeg-image-structure/v2"
)

type IPTCData struct {
	HasIPTC     bool
	Fields      map[string]string
	Caption     string
	Keywords    string
	Copyright   string
	Byline      string
	Credit      string
	Source      string
	City        string
	Country     string
	RawIPTC     []byte
}

func AnalyzeIPTC(filePath string) (*IPTCData, error) {
	data := &IPTCData{
		HasIPTC: false,
		Fields:  make(map[string]string),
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
		if segment.IsIptc() {
			data.HasIPTC = true
			data.RawIPTC = segment.Data
			
			// Parse IPTC data
			err = parseIPTCData(data, segment.Data)
			if err != nil {
				return nil, fmt.Errorf("failed to parse IPTC data: %w", err)
			}
			break
		}
	}

	return data, nil
}

func parseIPTCData(data *IPTCData, iptcBytes []byte) error {
	// Debug output (comment out for production)
	// fmt.Printf("DEBUG: Raw IPTC bytes length: %d\n", len(iptcBytes))
	
	// Basic IPTC parsing - IPTC uses a tag-length-value format
	// This is a simplified parser for common fields
	
	i := 0
	fieldsFound := 0
	for i < len(iptcBytes)-4 {
		// IPTC record format: 1C02TTLL...
		if i+3 >= len(iptcBytes) {
			break
		}
		
		if iptcBytes[i] != 0x1C {
			i++
			continue
		}
		
		record := iptcBytes[i+1]
		tag := iptcBytes[i+2]
		length := int(iptcBytes[i+3])
		
		// Handle multi-byte length
		if length >= 0x80 {
			if i+4 >= len(iptcBytes) {
				break
			}
			length = int(iptcBytes[i+4])
			i++ // Skip extra length byte
		}
		
		if i+4+length > len(iptcBytes) {
			break
		}
		
		value := string(iptcBytes[i+4 : i+4+length])
		fieldsFound++
		
		// fmt.Printf("DEBUG: IPTC Record %d, Tag %d (0x%02x), Length %d, Value: %s\n", 
		//	record, tag, tag, length, value)
		
		// Map common IPTC tags (Application Record 2)
		if record == 0x02 {
			switch tag {
			case 0x78: // Caption/Abstract
				data.Caption = value
				data.Fields["Caption"] = value
			case 0x19: // Keywords
				data.Keywords = value
				data.Fields["Keywords"] = value
			case 0x74: // Copyright Notice
				data.Copyright = value
				data.Fields["Copyright"] = value
			case 0x50: // By-line (Author)
				data.Byline = value
				data.Fields["Byline"] = value
			case 0x6E: // Credit
				data.Credit = value
				data.Fields["Credit"] = value
			case 0x73: // Source
				data.Source = value
				data.Fields["Source"] = value
			case 0x5A: // City
				data.City = value
				data.Fields["City"] = value
			case 0x65: // Country/Primary Location Name
				data.Country = value
				data.Fields["Country"] = value
			default:
				// Store other fields generically
				fieldName := fmt.Sprintf("Record%d_Tag%d", record, tag)
				data.Fields[fieldName] = value
			}
		} else {
			// Store non-Application records too
			fieldName := fmt.Sprintf("Record%d_Tag%d", record, tag)
			data.Fields[fieldName] = value
		}
		
		i += 4 + length
	}
	
	// fmt.Printf("DEBUG: Found %d IPTC fields total, stored %d in Fields map\n", fieldsFound, len(data.Fields))
	
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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