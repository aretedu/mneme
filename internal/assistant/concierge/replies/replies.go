package replies

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
)

//go:embed uk.json
var ukrainian []byte

type Book struct {
	variants map[string][]string
}

func Ukrainian() (*Book, error) {
	return Parse(ukrainian)
}

func Parse(raw []byte) (*Book, error) {
	var variants map[string][]string
	if err := json.Unmarshal(raw, &variants); err != nil {
		return nil, fmt.Errorf("parse replies: %w", err)
	}

	for key, list := range variants {
		if len(list) == 0 {
			return nil, fmt.Errorf("replies: %q has no variants", key)
		}
	}

	return &Book{variants: variants}, nil
}

func (b *Book) Has(key string) bool {
	_, ok := b.variants[key]
	return ok
}

func (b *Book) Keys() []string {
	out := make([]string, 0, len(b.variants))
	for k := range b.variants {
		out = append(out, k)
	}

	return out
}

func (b *Book) Variants(key string) []string {
	return b.variants[key]
}

type Vars map[string]string

func Count(n int) string {
	return strconv.Itoa(n)
}

func CardsAccusative(n int) string {
	word := "карток"

	switch tens, ones := n%100, n%10; {
	case tens >= 11 && tens <= 14:
	case ones == 1:
		word = "картку"
	case ones >= 2 && ones <= 4:
		word = "картки"
	}

	return strconv.Itoa(n) + " " + word
}

func DecksAccusative(n int) string {
	word := "наборів"

	switch tens, ones := n%100, n%10; {
	case tens >= 11 && tens <= 14:
	case ones == 1:
		word = "набір"
	case ones >= 2 && ones <= 4:
		word = "набори"
	}

	return strconv.Itoa(n) + " " + word
}

func fill(text string, vars Vars) string {
	for k, v := range vars {
		text = strings.ReplaceAll(text, "{"+k+"}", v)
	}

	return text
}

func (b *Book) Said(key string, vars Vars, text string) bool {
	for _, v := range b.variants[key] {
		if fill(v, vars) == text {
			return true
		}
	}

	return false
}

func (b *Book) Fresh(key string, vars Vars, avoid []string) bool {
	used := make(map[string]bool, len(avoid))
	for _, a := range avoid {
		used[a] = true
	}

	for _, v := range b.variants[key] {
		if !used[fill(v, vars)] {
			return true
		}
	}

	return false
}

func (b *Book) Pick(key, seed string, vars Vars, avoid []string) string {
	list, ok := b.variants[key]
	if !ok {
		return ""
	}

	used := make(map[string]bool, len(avoid))
	for _, a := range avoid {
		used[a] = true
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))

	start := int(h.Sum32() % uint32(len(list)))
	for i := range list {
		text := fill(list[(start+i)%len(list)], vars)
		if !used[text] {
			return text
		}
	}

	return fill(list[start], vars)
}

func (b *Book) Render(key, seed string, vars Vars) string {
	list, ok := b.variants[key]
	if !ok {
		return ""
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))

	text := list[int(h.Sum32()%uint32(len(list)))]
	for k, v := range vars {
		text = strings.ReplaceAll(text, "{"+k+"}", v)
	}

	return text
}
