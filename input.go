package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

const maxInputSize = 100 * 1024 * 1024 // 100MB

// ReadInput reads JSON from either a file argument or stdin
func ReadInput(filePath string) ([]byte, error) {
	var data []byte
	var err error

	if filePath != "" {
		// Check file size first
		info, statErr := os.Stat(filePath)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				return nil, &JPPError{Message: fmt.Sprintf("Error: File not found: %s", filePath)}
			}
			return nil, &JPPError{Message: fmt.Sprintf("Error: Cannot access file '%s'", filePath)}
		}
		if info.Size() > maxInputSize {
			return nil, &JPPError{Message: fmt.Sprintf("Error: File too large (%.1fMB). Maximum size is 100MB.", float64(info.Size())/(1024*1024))}
		}

		data, err = os.ReadFile(filePath)
		if err != nil {
			return nil, &JPPError{Message: fmt.Sprintf("Error: Cannot read file '%s'", filePath)}
		}
	} else {
		// Read from stdin with size limit
		limitedReader := io.LimitReader(os.Stdin, maxInputSize+1)
		data, err = io.ReadAll(limitedReader)
		if err != nil {
			return nil, &JPPError{Message: fmt.Sprintf("Error: Failed to read from stdin: %v", err)}
		}
		if int64(len(data)) > maxInputSize {
			return nil, &JPPError{Message: "Error: Input too large. Maximum size is 100MB."}
		}
	}

	if len(data) == 0 {
		return nil, ErrEmptyInput
	}

	// Handle encoding detection and conversion
	converted, encErr := detectAndConvertEncoding(data)
	if encErr != nil {
		return nil, encErr
	}
	return converted, nil
}

// detectAndConvertEncoding detects UTF-16 BOM and converts to UTF-8 if needed
func detectAndConvertEncoding(data []byte) ([]byte, error) {
	if len(data) >= 2 {
		if data[0] == 0xFF && data[1] == 0xFE {
			return convertUTF16LEToUTF8(data[2:])
		}
		if data[0] == 0xFE && data[1] == 0xFF {
			return convertUTF16BEToUTF8(data[2:])
		}
	}
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:], nil
	}
	if !utf8.Valid(data) {
		return nil, &JPPError{Message: "Error: Input contains invalid UTF-8 encoding. Please ensure the input is valid UTF-8 or UTF-16 (with BOM)."}
	}
	return data, nil
}

func convertUTF16LEToUTF8(data []byte) ([]byte, error) {
	if len(data)%2 != 0 {
		data = data[:len(data)-1]
	}
	result := make([]byte, 0, len(data))
	for i := 0; i < len(data); i += 2 {
		r := rune(data[i]) | rune(data[i+1])<<8
		// Handle surrogate pairs
		if r >= 0xD800 && r <= 0xDBFF && i+4 <= len(data) {
			low := rune(data[i+2]) | rune(data[i+3])<<8
			if low >= 0xDC00 && low <= 0xDFFF {
				r = 0x10000 + (r-0xD800)*0x400 + (low - 0xDC00)
				i += 2 // skip extra 2 bytes
			}
		}
		if r >= 0xD800 && r <= 0xDFFF {
			return nil, &JPPError{Message: "Error: Input contains invalid UTF-16 surrogate pairs"}
		}
		buf := make([]byte, utf8.UTFMax)
		n := utf8.EncodeRune(buf, r)
		result = append(result, buf[:n]...)
	}
	return result, nil
}

func convertUTF16BEToUTF8(data []byte) ([]byte, error) {
	if len(data)%2 != 0 {
		data = data[:len(data)-1]
	}
	result := make([]byte, 0, len(data))
	for i := 0; i < len(data); i += 2 {
		r := rune(data[i])<<8 | rune(data[i+1])
		// Handle surrogate pairs
		if r >= 0xD800 && r <= 0xDBFF && i+4 <= len(data) {
			low := rune(data[i+2])<<8 | rune(data[i+3])
			if low >= 0xDC00 && low <= 0xDFFF {
				r = 0x10000 + (r-0xD800)*0x400 + (low - 0xDC00)
				i += 2
			}
		}
		if r >= 0xD800 && r <= 0xDFFF {
			return nil, &JPPError{Message: "Error: Input contains invalid UTF-16 surrogate pairs"}
		}
		buf := make([]byte, utf8.UTFMax)
		n := utf8.EncodeRune(buf, r)
		result = append(result, buf[:n]...)
	}
	return result, nil
}
