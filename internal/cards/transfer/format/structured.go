package format

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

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

func WriteJSON(w io.Writer, doc Document) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	return encoder.Encode(doc)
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
