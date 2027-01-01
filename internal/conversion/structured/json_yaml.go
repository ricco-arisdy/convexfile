package structured

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

var decimalPattern = regexp.MustCompile(
	`^([+-]?)([0-9]*)(?:\.([0-9]*))?([eE][+-]?[0-9]+)?$`,
)

// decodeJSON decodes a single JSON value without losing numeric precision.
func decodeJSON(content []byte) (any, error) {
	if !utf8.Valid(content) {
		return nil, fmt.Errorf("JSON contains invalid UTF-8")
	}

	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()

	value, err := readJSONValue(decoder)
	if err != nil {
		return nil, err
	}

	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected content after JSON value")
	}

	return value, nil
}

// readJSONValue reads JSON values and rejects duplicate object keys.
func readJSONValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}

	delimiter, ok := token.(json.Delim)
	if !ok {
		return token, nil
	}

	switch delimiter {
	case '{':
		object := make(map[string]any)

		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}

			key, ok := keyToken.(string)
			if !ok {
				return nil, fmt.Errorf("invalid JSON object key")
			}

			if _, exists := object[key]; exists {
				return nil, fmt.Errorf(
					"duplicate JSON object key: %q",
					key,
				)
			}

			value, err := readJSONValue(decoder)
			if err != nil {
				return nil, err
			}

			object[key] = value
		}

		if _, err := decoder.Token(); err != nil {
			return nil, err
		}

		return object, nil

	case '[':
		array := make([]any, 0)

		for decoder.More() {
			value, err := readJSONValue(decoder)
			if err != nil {
				return nil, err
			}

			array = append(array, value)
		}

		if _, err := decoder.Token(); err != nil {
			return nil, err
		}

		return array, nil

	default:
		return nil, fmt.Errorf("unexpected JSON delimiter")
	}
}

// encodeJSON serializes a compatible value as formatted JSON.
func encodeJSON(value any) ([]byte, error) {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}

	return append(content, '\n'), nil
}

// decodeYAML decodes a single YAML document.
func decodeYAML(content []byte) (any, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(content))

	var document yaml.Node

	if err := decoder.Decode(&document); err != nil {
		return nil, err
	}

	var extra yaml.Node

	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf(
			"multiple YAML documents or trailing invalid content",
		)
	}

	return readYAMLValue(&document)
}

// readYAMLValue maps YAML nodes to JSON-compatible values.
func readYAMLValue(node *yaml.Node) (any, error) {
	switch node.Kind {
	case yaml.DocumentNode:
		if len(node.Content) != 1 {
			return nil, fmt.Errorf("invalid YAML document")
		}

		return readYAMLValue(node.Content[0])

	case yaml.MappingNode:
		if node.Tag != "!!map" || len(node.Content)%2 != 0 {
			return nil, fmt.Errorf("unsupported YAML mapping")
		}

		object := make(map[string]any)

		for i := 0; i < len(node.Content); i += 2 {
			keyNode := node.Content[i]

			if keyNode.Kind != yaml.ScalarNode ||
				keyNode.Tag != "!!str" {
				return nil, fmt.Errorf(
					"YAML mapping keys must be strings",
				)
			}

			key := keyNode.Value

			if _, exists := object[key]; exists {
				return nil, fmt.Errorf(
					"duplicate YAML mapping key: %q",
					key,
				)
			}

			value, err := readYAMLValue(node.Content[i+1])
			if err != nil {
				return nil, err
			}

			object[key] = value
		}

		return object, nil

	case yaml.SequenceNode:
		if node.Tag != "!!seq" {
			return nil, fmt.Errorf("unsupported YAML sequence")
		}

		array := make([]any, 0, len(node.Content))

		for _, item := range node.Content {
			value, err := readYAMLValue(item)
			if err != nil {
				return nil, err
			}

			array = append(array, value)
		}

		return array, nil

	case yaml.ScalarNode:
		return readYAMLScalar(node)

	case yaml.AliasNode:
		return nil, fmt.Errorf(
			"YAML aliases cannot be preserved directly in JSON",
		)

	default:
		return nil, fmt.Errorf("unsupported YAML node")
	}
}

// readYAMLScalar preserves compatible scalar types.
func readYAMLScalar(node *yaml.Node) (any, error) {
	switch node.Tag {
	case "!!str":
		return node.Value, nil

	case "!!null":
		switch strings.ToLower(node.Value) {
		case "", "null", "~":
			return nil, nil
		default:
			return nil, fmt.Errorf("invalid YAML null")
		}

	case "!!bool":
		switch strings.ToLower(node.Value) {
		case "true":
			return true, nil
		case "false":
			return false, nil
		default:
			return nil, fmt.Errorf("invalid YAML boolean")
		}

	case "!!int":
		value := strings.ReplaceAll(node.Value, "_", "")

		number, ok := new(big.Int).SetString(value, 0)
		if !ok {
			return nil, fmt.Errorf("invalid YAML integer")
		}

		return json.Number(number.String()), nil

	case "!!float":
		return normalizeYAMLDecimal(node.Value)

	default:
		return nil, fmt.Errorf(
			"unsupported YAML scalar type: %s",
			node.Tag,
		)
	}
}

// normalizeYAMLDecimal converts finite YAML numbers without float64 rounding.
func normalizeYAMLDecimal(value string) (json.Number, error) {
	value = strings.ReplaceAll(value, "_", "")

	parts := decimalPattern.FindStringSubmatch(value)
	if parts == nil || (parts[2] == "" && parts[3] == "") {
		return "", fmt.Errorf("unsupported YAML numeric value")
	}

	integer := strings.TrimLeft(parts[2], "0")
	if integer == "" {
		integer = "0"
	}

	fraction := parts[3]
	if fraction == "" {
		fraction = "0"
	}

	sign := ""
	if parts[1] == "-" {
		sign = "-"
	}

	result := sign + integer + "." + fraction + parts[4]

	if !json.Valid([]byte(result)) {
		return "", fmt.Errorf("invalid JSON numeric representation")
	}

	return json.Number(result), nil
}

// encodeYAML serializes JSON-compatible values into YAML.
func encodeYAML(value any) ([]byte, error) {
	node, err := buildYAMLNode(value)
	if err != nil {
		return nil, err
	}

	return yaml.Marshal(node)
}

// buildYAMLNode preserves value types during YAML serialization.
func buildYAMLNode(value any) (*yaml.Node, error) {
	switch item := value.(type) {
	case nil:
		return &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!null",
			Value: "null",
		}, nil

	case bool:
		return &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!bool",
			Value: fmt.Sprintf("%t", item),
		}, nil

	case string:
		return &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   "!!str",
			Style: yaml.DoubleQuotedStyle,
			Value: item,
		}, nil

	case json.Number:
		number := item.String()
		tag := "!!int"

		if strings.ContainsAny(number, ".eE") {
			tag = "!!float"
		}

		return &yaml.Node{
			Kind:  yaml.ScalarNode,
			Tag:   tag,
			Value: number,
		}, nil

	case []any:
		node := &yaml.Node{
			Kind: yaml.SequenceNode,
			Tag:  "!!seq",
		}

		for _, element := range item {
			child, err := buildYAMLNode(element)
			if err != nil {
				return nil, err
			}

			node.Content = append(node.Content, child)
		}

		return node, nil

	case map[string]any:
		node := &yaml.Node{
			Kind: yaml.MappingNode,
			Tag:  "!!map",
		}

		keys := make([]string, 0, len(item))

		for key := range item {
			keys = append(keys, key)
		}

		sort.Strings(keys)

		for _, key := range keys {
			keyNode, err := buildYAMLNode(key)
			if err != nil {
				return nil, err
			}

			valueNode, err := buildYAMLNode(item[key])
			if err != nil {
				return nil, err
			}

			node.Content = append(
				node.Content,
				keyNode,
				valueNode,
			)
		}

		return node, nil

	default:
		return nil, fmt.Errorf(
			"unsupported structured data type: %T",
			item,
		)
	}
}
