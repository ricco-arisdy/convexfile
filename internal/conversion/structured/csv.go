package structured

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// decodeCSV converts CSV records into JSON-compatible objects.
func decodeCSV(content []byte) (any, error) {
	content = bytes.TrimPrefix(
		content,
		[]byte{0xEF, 0xBB, 0xBF},
	)

	if !utf8.Valid(content) {
		return nil, fmt.Errorf("CSV contains invalid UTF-8")
	}

	reader := csv.NewReader(bytes.NewReader(content))

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf(
			"CSV must contain a header and at least one data row",
		)
	}

	headers := records[0]
	seen := make(map[string]bool)

	for _, header := range headers {
		if strings.TrimSpace(header) == "" {
			return nil, fmt.Errorf("CSV contains an empty header")
		}

		if seen[header] {
			return nil, fmt.Errorf(
				"duplicate CSV header: %q",
				header,
			)
		}

		seen[header] = true
	}

	result := make([]any, 0, len(records)-1)

	for _, record := range records[1:] {
		object := make(map[string]any)

		for index, header := range headers {
			object[header] = record[index]
		}

		result = append(result, object)
	}

	return result, nil
}

// encodeCSV serializes an array of consistent objects as CSV.
func encodeCSV(value any) ([]byte, error) {
	rows, ok := value.([]any)
	if !ok || len(rows) == 0 {
		return nil, fmt.Errorf(
			"CSV conversion requires a non-empty array of objects",
		)
	}

	first, ok := rows[0].(map[string]any)
	if !ok || len(first) == 0 {
		return nil, fmt.Errorf("invalid first CSV data object")
	}

	headers := make([]string, 0, len(first))

	for key := range first {
		if strings.TrimSpace(key) == "" ||
			strings.Contains(key, "\r\n") {
			return nil, fmt.Errorf(
				"unsupported CSV column name",
			)
		}

		headers = append(headers, key)
	}

	sort.Strings(headers)

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	if err := writer.Write(headers); err != nil {
		return nil, err
	}

	for _, item := range rows {
		object, ok := item.(map[string]any)
		if !ok || len(object) != len(headers) {
			return nil, fmt.Errorf(
				"JSON objects must have consistent CSV columns",
			)
		}

		record := make([]string, 0, len(headers))

		for _, header := range headers {
			value, exists := object[header]
			if !exists {
				return nil, fmt.Errorf(
					"missing CSV column: %q",
					header,
				)
			}

			field, err := csvFieldValue(value)
			if err != nil {
				return nil, err
			}

			record = append(record, field)
		}

		if len(record) == 1 && record[0] == "" {
			writer.Flush()

			if err := writer.Error(); err != nil {
				return nil, err
			}

			buffer.WriteString("\"\"\n")
			continue
		}

		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// csvFieldValue converts supported scalar values into CSV fields.
func csvFieldValue(value any) (string, error) {
	switch item := value.(type) {
	case string:
		if strings.Contains(item, "\r\n") {
			return "", fmt.Errorf(
				"CSV field contains line endings that cannot be preserved exactly",
			)
		}

		return item, nil

	case json.Number:
		return item.String(), nil

	case bool:
		return strconv.FormatBool(item), nil

	case nil:
		return "", fmt.Errorf(
			"null values cannot be preserved in CSV",
		)

	default:
		return "", fmt.Errorf(
			"nested or unsupported CSV field type: %T",
			item,
		)
	}
}
