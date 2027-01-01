package structured

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"unicode/utf8"
)

const jsonXMLNamespace = "urn:convexfile:json"

// encodeXML serializes JSON-compatible values into typed XML.
func encodeXML(value any) ([]byte, error) {
	var buffer bytes.Buffer

	buffer.WriteString(xml.Header)

	encoder := xml.NewEncoder(&buffer)
	encoder.Indent("", "  ")

	if err := writeXMLValue(
		encoder,
		"json",
		nil,
		value,
		true,
	); err != nil {
		return nil, err
	}

	if err := encoder.Flush(); err != nil {
		return nil, err
	}

	buffer.WriteByte('\n')

	return buffer.Bytes(), nil
}

// writeXMLValue writes a JSON-compatible value as an XML element.
func writeXMLValue(
	encoder *xml.Encoder,
	elementName string,
	memberName *string,
	value any,
	root bool,
) error {
	element := xml.StartElement{
		Name: xml.Name{
			Local: elementName,
		},
	}

	if root {
		element.Attr = append(element.Attr, xml.Attr{
			Name:  xml.Name{Local: "xmlns"},
			Value: jsonXMLNamespace,
		})
	}

	if memberName != nil {
		if !isValidXMLText(*memberName) {
			return fmt.Errorf(
				"object key contains unsupported XML characters",
			)
		}

		element.Attr = append(element.Attr, xml.Attr{
			Name:  xml.Name{Local: "name"},
			Value: *memberName,
		})
	}

	var valueType string
	var scalarValue string

	switch item := value.(type) {
	case nil:
		valueType = "null"

	case string:
		valueType = "string"
		scalarValue = item

	case bool:
		valueType = "boolean"
		scalarValue = strconv.FormatBool(item)

	case json.Number:
		valueType = "number"
		scalarValue = item.String()

	case []any:
		valueType = "array"

	case map[string]any:
		valueType = "object"

	default:
		return fmt.Errorf(
			"unsupported XML value type: %T",
			item,
		)
	}

	if !isValidXMLText(scalarValue) {
		return fmt.Errorf(
			"value contains unsupported XML characters",
		)
	}

	element.Attr = append(element.Attr, xml.Attr{
		Name:  xml.Name{Local: "type"},
		Value: valueType,
	})

	if err := encoder.EncodeToken(element); err != nil {
		return err
	}

	switch item := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(item))

		for key := range item {
			keys = append(keys, key)
		}

		sort.Strings(keys)

		for _, key := range keys {
			if err := writeXMLValue(
				encoder,
				"member",
				&key,
				item[key],
				false,
			); err != nil {
				return err
			}
		}

	case []any:
		for _, child := range item {
			if err := writeXMLValue(
				encoder,
				"item",
				nil,
				child,
				false,
			); err != nil {
				return err
			}
		}

	default:
		if scalarValue != "" {
			if err := encoder.EncodeToken(
				xml.CharData(scalarValue),
			); err != nil {
				return err
			}
		}
	}

	return encoder.EncodeToken(element.End())
}

// isValidXMLText rejects characters prohibited by XML 1.0.
func isValidXMLText(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}

	for _, character := range value {
		switch {
		case character == '\t',
			character == '\n',
			character == '\r':

		case character >= 0x20 &&
			character <= 0xD7FF:

		case character >= 0xE000 &&
			character <= 0xFFFD:

		case character >= 0x10000 &&
			character <= 0x10FFFF:

		default:
			return false
		}
	}

	return true
}
