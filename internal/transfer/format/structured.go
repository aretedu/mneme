package format

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

var allowedYAMLTags = map[string]bool{
	"":       true,
	"!!str":  true,
	"!!int":  true,
	"!!map":  true,
	"!!seq":  true,
	"!!null": true,
	"!!bool": true,
}

func ParseJSON(raw []byte, limits Limits) (Document, error) {
	if int64(len(raw)) > limits.MaxTextBytes {
		return Document{}, invalid("the file is larger than %d bytes", limits.MaxTextBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, utf8BOM)))
	decoder.DisallowUnknownFields()
	var doc Document
	if err := decoder.Decode(&doc); err != nil {
		return Document{}, invalid("the file is not a valid mneme JSON deck: %s", jsonProblem(err))
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Document{}, invalid("the file must contain a single JSON document")
	}
	if err := checkHeader(doc); err != nil {
		return Document{}, err
	}
	return doc, nil
}

func ParseYAML(raw []byte, limits Limits) (Document, error) {
	if int64(len(raw)) > limits.MaxTextBytes {
		return Document{}, invalid("the file is larger than %d bytes", limits.MaxTextBytes)
	}
	raw = bytes.TrimPrefix(raw, utf8BOM)

	var root yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	if err := decoder.Decode(&root); err != nil {
		return Document{}, invalid("the file is not valid YAML")
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return Document{}, invalid("the file must contain a single YAML document")
	}
	nodes := 0
	if err := inspectYAML(&root, 0, &nodes, limits); err != nil {
		return Document{}, err
	}

	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	var doc Document
	if err := strict.Decode(&doc); err != nil {
		return Document{}, invalid("the file is not a valid mneme YAML deck")
	}
	if err := checkHeader(doc); err != nil {
		return Document{}, err
	}
	return doc, nil
}

func inspectYAML(node *yaml.Node, depth int, count *int, limits Limits) error {
	*count++
	switch {
	case *count > limits.MaxYAMLNodes:
		return invalid("the YAML file is too complex")
	case depth > limits.MaxYAMLDepth:
		return invalid("the YAML file is nested too deeply")
	case node.Kind == yaml.AliasNode || node.Anchor != "":
		return invalid("YAML anchors and aliases are not allowed")
	case !allowedYAMLTags[node.Tag] && node.Style&yaml.TaggedStyle != 0:
		return invalid("YAML tag %q is not allowed", node.Tag)
	case node.Kind == yaml.MappingNode && hasMergeKey(node):
		return invalid("YAML merge keys are not allowed")
	}
	for _, child := range node.Content {
		if err := inspectYAML(child, depth+1, count, limits); err != nil {
			return err
		}
	}
	return nil
}

func hasMergeKey(node *yaml.Node) bool {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "<<" && node.Content[i].Tag == "!!merge" {
			return true
		}
	}
	return false
}

func WriteJSON(w io.Writer, doc Document) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}

func WriteYAML(w io.Writer, doc Document) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	if err := encoder.Encode(doc); err != nil {
		return err
	}
	return encoder.Close()
}

func jsonProblem(err error) string {
	if syntax, ok := errors.AsType[*json.SyntaxError](err); ok {
		return fmt.Sprintf("syntax error at byte %d", syntax.Offset)
	}
	if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return fmt.Sprintf("field %q has the wrong type", typeErr.Field)
	}
	return err.Error()
}
