package structured

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// xmlNode represents an XML element and its ordered content.
type xmlNode struct {
	name    xml.Name
	attrs   []xml.Attr
	content []any
}

// decodeXML parses typed ConvexFile XML or general XML documents.
func decodeXML(content []byte) (any, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.Strict = true

	var root *xmlNode

	for {
		token, err := decoder.Token()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		switch item := token.(type) {
		case xml.StartElement:
			if root != nil {
				return nil, fmt.Errorf("multiple XML root elements")
			}

			root, err = readXMLNode(decoder, item)
			if err != nil {
				return nil, err
			}

		case xml.CharData:
			if strings.TrimSpace(string(item)) != "" {
				return nil, fmt.Errorf("unexpected text outside XML root")
			}

		case xml.Directive:
			return nil, fmt.Errorf("XML directives are not supported")

		case xml.ProcInst:
			if item.Target != "xml" || root != nil {
				return nil, fmt.Errorf(
					"unsupported XML processing instruction",
				)
			}
		}
	}

	if root == nil {
		return nil, fmt.Errorf("XML document has no root element")
	}

	if root.name.Space == jsonXMLNamespace &&
		root.name.Local == "json" {
		return readTypedXML(root, "json")
	}

	return mapGeneralXML(root), nil
}

// readXMLNode preserves element names, attributes, and content order.
func readXMLNode(
	decoder *xml.Decoder,
	start xml.StartElement,
) (*xmlNode, error) {
	node := &xmlNode{
		name:    start.Name,
		attrs:   start.Attr,
		content: make([]any, 0),
	}

	attributes := make(map[xml.Name]bool)

	for _, attr := range start.Attr {
		if attributes[attr.Name] {
			return nil, fmt.Errorf("duplicate XML attribute")
		}

		attributes[attr.Name] = true
	}

	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		switch item := token.(type) {
		case xml.StartElement:
			child, err := readXMLNode(decoder, item)
			if err != nil {
				return nil, err
			}

			node.content = append(node.content, child)

		case xml.CharData:
			text := string(item)

			if len(node.content) > 0 {
				last := len(node.content) - 1

				if previous, ok := node.content[last].(string); ok {
					node.content[last] = previous + text
					continue
				}
			}

			node.content = append(node.content, text)

		case xml.EndElement:
			if item.Name != start.Name {
				return nil, fmt.Errorf("mismatched XML element")
			}

			return node, nil

		case xml.Directive, xml.ProcInst:
			return nil, fmt.Errorf(
				"unsupported XML directive or processing instruction",
			)
		}
	}
}

// xmlAttribute returns an unqualified XML attribute.
func xmlAttribute(node *xmlNode, name string) (string, bool) {
	for _, attr := range node.attrs {
		if attr.Name.Space == "" &&
			attr.Name.Local == name {
			return attr.Value, true
		}
	}

	return "", false
}

// readTypedXML restores the original JSON-compatible data types.
func readTypedXML(
	node *xmlNode,
	expectedName string,
) (any, error) {
	if node.name.Space != jsonXMLNamespace ||
		node.name.Local != expectedName {
		return nil, fmt.Errorf("invalid typed XML element")
	}

	valueType, exists := xmlAttribute(node, "type")
	if !exists {
		return nil, fmt.Errorf("missing XML value type")
	}

	_, hasMemberName := xmlAttribute(node, "name")

	if (expectedName == "member") != hasMemberName {
		return nil, fmt.Errorf("invalid XML member name")
	}

	for _, attr := range node.attrs {
		if attr.Name.Space == "xmlns" ||
			(attr.Name.Space == "" &&
				attr.Name.Local == "xmlns") {
			continue
		}

		if attr.Name.Space != "" ||
			(attr.Name.Local != "type" &&
				attr.Name.Local != "name") {
			return nil, fmt.Errorf(
				"unsupported typed XML attribute",
			)
		}
	}

	var text strings.Builder
	children := make([]*xmlNode, 0)

	for _, item := range node.content {
		switch value := item.(type) {
		case string:
			text.WriteString(value)

		case *xmlNode:
			children = append(children, value)
		}
	}

	switch valueType {
	case "object":
		if strings.TrimSpace(text.String()) != "" {
			return nil, fmt.Errorf("unexpected XML object text")
		}

		object := make(map[string]any)

		for _, child := range children {
			key, exists := xmlAttribute(child, "name")
			if !exists {
				return nil, fmt.Errorf("missing XML member name")
			}

			if _, duplicate := object[key]; duplicate {
				return nil, fmt.Errorf("duplicate XML member name")
			}

			value, err := readTypedXML(child, "member")
			if err != nil {
				return nil, err
			}

			object[key] = value
		}

		return object, nil

	case "array":
		if strings.TrimSpace(text.String()) != "" {
			return nil, fmt.Errorf("unexpected XML array text")
		}

		array := make([]any, 0, len(children))

		for _, child := range children {
			value, err := readTypedXML(child, "item")
			if err != nil {
				return nil, err
			}

			array = append(array, value)
		}

		return array, nil
	}

	if len(children) != 0 {
		return nil, fmt.Errorf("unexpected child in XML scalar")
	}

	switch valueType {
	case "string":
		return text.String(), nil

	case "number":
		value, err := decodeJSON([]byte(text.String()))
		if err != nil {
			return nil, err
		}

		number, ok := value.(json.Number)
		if !ok {
			return nil, fmt.Errorf("invalid XML numeric value")
		}

		return number, nil

	case "boolean":
		switch text.String() {
		case "true":
			return true, nil
		case "false":
			return false, nil
		default:
			return nil, fmt.Errorf("invalid XML boolean value")
		}

	case "null":
		if strings.TrimSpace(text.String()) != "" {
			return nil, fmt.Errorf("invalid XML null value")
		}

		return nil, nil

	default:
		return nil, fmt.Errorf(
			"unsupported XML value type: %s",
			valueType,
		)
	}
}

// mapGeneralXML represents ordinary XML using ordered JSON content.
func mapGeneralXML(node *xmlNode) map[string]any {
	result := map[string]any{
		"name": node.name.Local,
	}

	if node.name.Space != "" {
		result["namespace"] = node.name.Space
	}

	if len(node.attrs) > 0 {
		attributes := make([]any, 0, len(node.attrs))

		for _, attr := range node.attrs {
			value := map[string]any{
				"name":  attr.Name.Local,
				"value": attr.Value,
			}

			if attr.Name.Space != "" {
				value["namespace"] = attr.Name.Space
			}

			attributes = append(attributes, value)
		}

		result["attributes"] = attributes
	}

	content := make([]any, 0, len(node.content))

	for _, item := range node.content {
		switch value := item.(type) {
		case string:
			content = append(content, value)

		case *xmlNode:
			content = append(content, mapGeneralXML(value))
		}
	}

	result["content"] = content

	return result
}
