package structured

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// decodeTOML parses a TOML document into compatible structured values.
func decodeTOML(content []byte) (any, error) {
	if !utf8.Valid(content) {
		return nil, fmt.Errorf("TOML contains invalid UTF-8")
	}

	if err := validateTOMLNumbers(content); err != nil {
		return nil, err
	}

	var value map[string]any

	if err := toml.Unmarshal(content, &value); err != nil {
		return nil, err
	}

	return normalizeTOMLValue(value)
}

// validateTOMLNumbers inspects original floating-point literals.
func validateTOMLNumbers(content []byte) error {
	var parser unstable.Parser

	parser.Reset(content)

	for parser.NextExpression() {
		if err := inspectTOMLNode(
			&parser,
			parser.Expression(),
		); err != nil {
			return err
		}
	}

	return parser.Error()
}

// inspectTOMLNode checks numeric values before decoding.
func inspectTOMLNode(
	parser *unstable.Parser,
	node *unstable.Node,
) error {
	if node.Kind == unstable.Float {
		literal := string(parser.Raw(node.Raw))

		if literal == "" {
			literal = string(node.Data)
		}

		if _, err := parseCompatibleFloat(literal); err != nil {
			return err
		}
	}

	children := node.Children()

	for children.Next() {
		if err := inspectTOMLNode(
			parser,
			children.Node(),
		); err != nil {
			return err
		}
	}

	return nil
}

// normalizeTOMLValue maps decoded values to JSON-compatible types.
func normalizeTOMLValue(value any) (any, error) {
	switch item := value.(type) {
	case string:
		return item, nil

	case bool:
		return item, nil

	case int:
		return json.Number(strconv.Itoa(item)), nil

	case int64:
		return json.Number(
			strconv.FormatInt(item, 10),
		), nil

	case float64:
		if math.IsNaN(item) || math.IsInf(item, 0) {
			return nil, fmt.Errorf(
				"non-finite TOML numbers are not supported",
			)
		}

		return json.Number(formatTOMLFloat(item)), nil

	case []any:
		array := make([]any, 0, len(item))

		for _, element := range item {
			normalized, err := normalizeTOMLValue(element)
			if err != nil {
				return nil, err
			}

			array = append(array, normalized)
		}

		return array, nil

	case []map[string]any:
		array := make([]any, 0, len(item))

		for _, element := range item {
			normalized, err := normalizeTOMLValue(element)
			if err != nil {
				return nil, err
			}

			array = append(array, normalized)
		}

		return array, nil

	case map[string]any:
		object := make(map[string]any)

		for key, element := range item {
			normalized, err := normalizeTOMLValue(element)
			if err != nil {
				return nil, err
			}

			object[key] = normalized
		}

		return object, nil

	default:
		return nil, fmt.Errorf(
			"unsupported TOML value type: %T",
			item,
		)
	}
}

// encodeTOML serializes compatible structured data into TOML.
func encodeTOML(value any) ([]byte, error) {
	object, ok := value.(map[string]any)

	if !ok || len(object) == 0 {
		return nil, fmt.Errorf(
			"TOML conversion requires a non-empty root object",
		)
	}

	prepared, err := prepareTOMLValue(object)
	if err != nil {
		return nil, err
	}

	return toml.Marshal(prepared)
}

// prepareTOMLValue validates data before TOML serialization.
func prepareTOMLValue(value any) (any, error) {
	switch item := value.(type) {
	case string:
		return item, nil

	case bool:
		return item, nil

	case nil:
		return nil, fmt.Errorf(
			"null values cannot be represented in TOML",
		)

	case json.Number:
		number := item.String()

		if strings.ContainsAny(number, ".eE") {
			return parseCompatibleFloat(number)
		}

		integer, err := strconv.ParseInt(number, 10, 64)
		if err != nil {
			return nil, fmt.Errorf(
				"integer exceeds supported TOML range: %w",
				err,
			)
		}

		return integer, nil

	case []any:
		array := make([]any, 0, len(item))

		for _, element := range item {
			prepared, err := prepareTOMLValue(element)
			if err != nil {
				return nil, err
			}

			array = append(array, prepared)
		}

		return array, nil

	case map[string]any:
		object := make(map[string]any)

		for key, element := range item {
			prepared, err := prepareTOMLValue(element)
			if err != nil {
				return nil, err
			}

			object[key] = prepared
		}

		return object, nil

	default:
		return nil, fmt.Errorf(
			"unsupported TOML input type: %T",
			item,
		)
	}
}

// parseCompatibleFloat rejects numbers that lose decimal precision.
func parseCompatibleFloat(literal string) (float64, error) {
	literal = strings.ReplaceAll(literal, "_", "")

	number, err := strconv.ParseFloat(literal, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, fmt.Errorf(
			"unsupported floating-point value: %s",
			literal,
		)
	}

	original, err := canonicalDecimal(literal)
	if err != nil {
		return 0, err
	}

	converted, err := canonicalDecimal(
		formatTOMLFloat(number),
	)
	if err != nil {
		return 0, err
	}

	if original != converted {
		return 0, fmt.Errorf(
			"floating-point conversion would lose precision: %s",
			literal,
		)
	}

	return number, nil
}

// formatTOMLFloat preserves floating-point number classification.
func formatTOMLFloat(value float64) string {
	result := strconv.FormatFloat(value, 'g', -1, 64)

	if !strings.ContainsAny(result, ".eE") {
		result += ".0"
	}

	return result
}

// canonicalDecimal normalizes equivalent decimal representations.
func canonicalDecimal(value string) (string, error) {
	parts := decimalPattern.FindStringSubmatch(value)

	if parts == nil || (parts[2] == "" && parts[3] == "") {
		return "", fmt.Errorf("invalid decimal number")
	}

	digits := strings.TrimLeft(parts[2]+parts[3], "0")

	if digits == "" {
		if parts[1] == "-" {
			return "-0", nil
		}

		return "0", nil
	}

	trimmed := strings.TrimRight(digits, "0")
	exponent := new(big.Int)

	if parts[4] != "" {
		if _, ok := exponent.SetString(parts[4][1:], 10); !ok {
			return "", fmt.Errorf("invalid decimal exponent")
		}
	}

	offset := len(digits) - len(trimmed) - len(parts[3])

	exponent.Add(
		exponent,
		big.NewInt(int64(offset)),
	)

	sign := ""

	if parts[1] == "-" {
		sign = "-"
	}

	return sign + trimmed + "e" + exponent.String(), nil
}
