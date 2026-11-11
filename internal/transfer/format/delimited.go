package format

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
)

var (
	questionHeaders = map[string]bool{"question": true, "front": true, "title": true}
	answerHeaders   = map[string]bool{"answer": true, "back": true, "content": true}
	formulaPrefixes = "=+-@\t\r"
	utf8BOM         = []byte{0xEF, 0xBB, 0xBF}
)

func ParseDelimited(raw []byte, comma rune, limits Limits) ([]Card, error) {
	if int64(len(raw)) > limits.MaxTextBytes {
		return nil, invalid("the file is larger than %d bytes", limits.MaxTextBytes)
	}
	raw = bytes.TrimPrefix(raw, utf8BOM)
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma = comma
	reader.FieldsPerRecord = -1
	reader.ReuseRecord = false

	var cards []Card
	line := 0
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if parseErr, ok := errors.AsType[*csv.ParseError](err); ok {
			return nil, invalid("line %d: %s", parseErr.Line, parseErr.Err)
		}
		if err != nil {
			return nil, invalid("the file is not valid %s", delimiterName(comma))
		}
		if line == 1 && isHeader(record) {
			continue
		}
		if len(record) == 1 && strings.TrimSpace(record[0]) == "" {
			continue
		}
		if len(record) < 2 {
			return nil, invalid("line %d: expected a question and an answer", line)
		}
		if len(cards) >= limits.MaxCards {
			return nil, invalid("the file has more than %d cards", limits.MaxCards)
		}
		cards = append(cards, Card{Question: record[0], Answer: record[1]})
	}
	return cards, nil
}

func WriteDelimited(w io.Writer, comma rune, cards []Card) error {
	writer := csv.NewWriter(w)
	writer.Comma = comma
	if err := writer.Write([]string{"question", "answer"}); err != nil {
		return err
	}
	for _, card := range cards {
		if err := writer.Write([]string{neutralize(card.Question), neutralize(card.Answer)}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func neutralize(cell string) string {
	if cell != "" && strings.ContainsRune(formulaPrefixes, rune(cell[0])) {
		return "'" + cell
	}
	return cell
}

func isHeader(record []string) bool {
	return len(record) >= 2 &&
		questionHeaders[strings.ToLower(strings.TrimSpace(record[0]))] &&
		answerHeaders[strings.ToLower(strings.TrimSpace(record[1]))]
}

func delimiterName(comma rune) string {
	if comma == '\t' {
		return "TSV"
	}
	return "CSV"
}
