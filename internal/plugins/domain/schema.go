package domain

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aretedu/mneme-cards/internal/content"
)

type FieldType string

const (
	TypeString  FieldType = "string"
	TypeText    FieldType = "text"
	TypeInteger FieldType = "integer"
	TypeNumber  FieldType = "number"
	TypeBoolean FieldType = "boolean"
	TypeEnum    FieldType = "enum"
)

type Field struct {
	Name        string    `json:"name"`
	Type        FieldType `json:"type"`
	Label       string    `json:"label"`
	Hint        string    `json:"hint,omitempty"`
	Required    bool      `json:"required,omitempty"`
	Default     any       `json:"default,omitempty"`
	MaxLength   int       `json:"maxLength,omitempty"`
	Min         *float64  `json:"min,omitempty"`
	Max         *float64  `json:"max,omitempty"`
	Values      []string  `json:"values,omitempty"`
	Labels      []string  `json:"labels,omitempty"`
	Pattern     string    `json:"pattern,omitempty"`
	KeepSpaces  bool      `json:"keepSpaces,omitempty"`
	Widget      string    `json:"widget,omitempty"`
	pattern     *regexp.Regexp
	description string
}

type Manifest struct {
	ID          string              `json:"id"`
	Version     int                 `json:"version"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Author      string              `json:"author"`
	Builtin     bool                `json:"builtin"`
	Placements  []content.Placement `json:"placements"`
	Fields      []Field             `json:"fields"`
	Hooks       Hooks               `json:"-"`
}

type Hooks struct {
	Check  func(params content.Params) error
	Plain  func(params content.Params) string
	Spoken func(params content.Params) string
	Voice  func(params content.Params) string
}

func Float(v float64) *float64 {
	return &v
}

func (m Manifest) Validate() error {
	var problems []string
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`).MatchString(m.ID) {
		problems = append(problems, "id must be 2-32 lowercase letters, digits or -")
	}
	if m.Version < 1 {
		problems = append(problems, "version must be positive")
	}
	if len(m.Placements) == 0 {
		problems = append(problems, "at least one placement")
	}
	seen := map[string]bool{}
	for i := range m.Fields {
		f := &m.Fields[i]
		if f.Name == "" || seen[f.Name] {
			problems = append(problems, fmt.Sprintf("field %d: name is empty or repeated", i+1))
		}
		seen[f.Name] = true
		if f.Type == TypeEnum && len(f.Values) == 0 {
			problems = append(problems, fmt.Sprintf("field %s: enum needs values", f.Name))
		}
		if f.Pattern != "" {
			re, err := regexp.Compile(f.Pattern)
			if err != nil {
				problems = append(problems, fmt.Sprintf("field %s: bad pattern", f.Name))
			}
			f.pattern = re
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("plugin %s: %s", m.ID, strings.Join(problems, "; "))
	}
	return nil
}

func (m Manifest) Allows(p content.Placement) bool {
	return slices.Contains(m.Placements, p)
}

func (m Manifest) CheckParams(params content.Params) (content.Params, error) {
	var problems []string
	out := content.Params{}
	known := map[string]bool{}
	for _, f := range m.Fields {
		known[f.Name] = true
		raw, present := params[f.Name]
		if !present || raw == nil {
			if f.Required {
				problems = append(problems, fmt.Sprintf("%s is required", f.Name))
			} else if f.Default != nil {
				out[f.Name] = f.Default
			}
			continue
		}
		value, err := f.check(raw)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s %s", f.Name, err.Error()))
			continue
		}
		if s, ok := value.(string); ok && s == "" && !f.Required {
			continue
		}
		out[f.Name] = value
	}
	for name := range params {
		if !known[name] {
			problems = append(problems, fmt.Sprintf("unknown parameter %q", name))
		}
	}
	if len(problems) == 0 && m.Hooks.Check != nil {
		if err := m.Hooks.Check(out); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) > 0 {
		slices.Sort(problems)
		return nil, fmt.Errorf("%s: %s", m.ID, strings.Join(problems, ", "))
	}
	return out, nil
}

func (f Field) check(raw any) (any, error) {
	switch f.Type {
	case TypeString, TypeText:
		s, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("must be a string")
		}
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return nil, fmt.Errorf("is not valid text")
		}
		s = strings.ReplaceAll(s, "\r", "")
		if !f.KeepSpaces {
			s = strings.TrimSpace(s)
		}
		if f.Type == TypeString && strings.Contains(s, "\n") {
			return nil, fmt.Errorf("must be one line")
		}
		if f.Required && strings.TrimSpace(s) == "" {
			return nil, fmt.Errorf("is required")
		}
		if f.MaxLength > 0 && utf8.RuneCountInString(s) > f.MaxLength {
			return nil, fmt.Errorf("is longer than %d characters", f.MaxLength)
		}
		if f.pattern != nil && s != "" && !f.pattern.MatchString(s) {
			return nil, fmt.Errorf("has a wrong format")
		}
		return s, nil
	case TypeInteger, TypeNumber:
		n, ok := raw.(float64)
		if !ok {
			if i, isInt := raw.(int); isInt {
				n, ok = float64(i), true
			}
		}
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("must be a number")
		}
		if f.Type == TypeInteger && n != math.Trunc(n) {
			return nil, fmt.Errorf("must be a whole number")
		}
		if f.Min != nil && n < *f.Min || f.Max != nil && n > *f.Max {
			return nil, fmt.Errorf("is out of range")
		}
		return n, nil
	case TypeBoolean:
		b, ok := raw.(bool)
		if !ok {
			return nil, fmt.Errorf("must be true or false")
		}
		return b, nil
	case TypeEnum:
		s, ok := raw.(string)
		if !ok || !slices.Contains(f.Values, s) {
			return nil, fmt.Errorf("must be one of %s", strings.Join(f.Values, ", "))
		}
		return s, nil
	}
	return nil, fmt.Errorf("has an unknown type")
}

func String(params content.Params, name string) string {
	s, _ := params[name].(string)
	return s
}
