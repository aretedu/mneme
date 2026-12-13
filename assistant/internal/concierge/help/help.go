package help

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed uk.json
var ukrainian []byte

type Article struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	What     string   `json:"what"`
	Examples []string `json:"examples"`
	Answer   string   `json:"answer"`
}

type Book struct {
	list []Article
	byID map[string]Article
}

func Ukrainian() (*Book, error) {
	return Parse(ukrainian)
}

func Parse(raw []byte) (*Book, error) {
	var list []Article
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("parse help: %w", err)
	}

	b := &Book{list: list, byID: make(map[string]Article, len(list))}
	for _, a := range list {
		switch {
		case a.ID == "" || strings.ContainsAny(a.ID, " \t"):
			return nil, fmt.Errorf("help: bad id %q", a.ID)
		case b.byID[a.ID].ID != "":
			return nil, fmt.Errorf("help: duplicate id %q", a.ID)
		case strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.What) == "" || strings.TrimSpace(a.Answer) == "":
			return nil, fmt.Errorf("help: %q needs a title, what and answer", a.ID)
		case len(a.Examples) < 2:
			return nil, fmt.Errorf("help: %q needs at least two examples", a.ID)
		}

		b.byID[a.ID] = a
	}

	return b, nil
}

func (b *Book) All() []Article {
	return b.list
}

func (b *Book) Get(id string) (Article, bool) {
	a, ok := b.byID[id]
	return a, ok
}
