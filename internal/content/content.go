package content

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	BlockParagraph = "paragraph"
	BlockPlugin    = "plugin"
	NodeText       = "text"
	NodePlugin     = "plugin"
)

type Placement string

const (
	Inline Placement = "inline"
	Block  Placement = "block"
)

var ErrInvalid = errors.New("invalid card content")

type Error struct {
	Problems []string
}

func (e *Error) Error() string {
	shown := e.Problems
	if len(shown) > 5 {
		shown = shown[:5]
	}
	msg := strings.Join(shown, "; ")
	if extra := len(e.Problems) - len(shown); extra > 0 {
		msg += fmt.Sprintf("; and %d more", extra)
	}
	return msg
}

func (e *Error) Is(target error) bool {
	return target == ErrInvalid
}

type Params = map[string]any

type Node struct {
	Type    string `json:"type"`
	Text    string `json:"text,omitempty"`
	Plugin  string `json:"plugin,omitempty"`
	Version int    `json:"version,omitempty"`
	Params  Params `json:"params,omitempty"`
}

type BlockNode struct {
	Type    string `json:"type"`
	Content []Node `json:"content,omitempty"`
	Plugin  string `json:"plugin,omitempty"`
	Version int    `json:"version,omitempty"`
	Params  Params `json:"params,omitempty"`
}

type Document struct {
	Blocks []BlockNode `json:"blocks"`
}

type Plugins interface {
	Check(plugin string, version int, placement Placement, params Params) (Params, error)
	Plain(plugin string, params Params) string
	Spoken(plugin string, params Params) string
	Voice(plugin string, params Params) string
}

type Limits struct {
	MaxBlocks     int
	MaxNodes      int
	MaxTextRunes  int
	MaxEncodedLen int
}

func DefaultLimits() Limits {
	return Limits{MaxBlocks: 40, MaxNodes: 200, MaxTextRunes: 5000, MaxEncodedLen: 32 << 10}
}

func FromText(s string) Document {
	doc := Document{Blocks: []BlockNode{}}
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		doc.Blocks = append(doc.Blocks, BlockNode{Type: BlockParagraph, Content: []Node{{Type: NodeText, Text: strings.TrimRight(line, " \t")}}})
	}
	return doc
}

func Normalize(doc Document, plugins Plugins, limits Limits) (Document, error) {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	out := Document{Blocks: make([]BlockNode, 0, len(doc.Blocks))}
	if len(doc.Blocks) > limits.MaxBlocks {
		return Document{}, &Error{Problems: []string{fmt.Sprintf("at most %d blocks", limits.MaxBlocks)}}
	}
	nodes, runes := 0, 0
	for i, b := range doc.Blocks {
		where := fmt.Sprintf("block %d", i+1)
		switch b.Type {
		case BlockParagraph:
			if b.Plugin != "" || b.Version != 0 || b.Params != nil {
				add("%s: a paragraph has no plugin fields", where)
				continue
			}
			var content []Node
			for j, n := range b.Content {
				nodes++
				at := fmt.Sprintf("%s, node %d", where, j+1)
				switch n.Type {
				case NodeText:
					if n.Plugin != "" || n.Version != 0 || n.Params != nil {
						add("%s: text has no plugin fields", at)
						continue
					}
					if !utf8.ValidString(n.Text) || strings.ContainsRune(n.Text, 0) {
						add("%s: text is not valid", at)
						continue
					}
					text := strings.ReplaceAll(n.Text, "\r", "")
					runes += utf8.RuneCountInString(text)
					if text == "" {
						continue
					}
					if k := len(content) - 1; k >= 0 && content[k].Type == NodeText {
						content[k].Text += text
						continue
					}
					content = append(content, Node{Type: NodeText, Text: text})
				case NodePlugin:
					if n.Text != "" {
						add("%s: a plugin node has no text", at)
						continue
					}
					params, err := plugins.Check(n.Plugin, n.Version, Inline, n.Params)
					if err != nil {
						add("%s: %s", at, err.Error())
						continue
					}
					content = append(content, Node{Type: NodePlugin, Plugin: n.Plugin, Version: n.Version, Params: params})
				default:
					add("%s: type must be text or plugin", at)
				}
			}
			content = trim(content)
			if len(content) == 0 {
				continue
			}
			out.Blocks = append(out.Blocks, BlockNode{Type: BlockParagraph, Content: content})
		case BlockPlugin:
			nodes++
			if len(b.Content) > 0 {
				add("%s: a plugin block has no content", where)
				continue
			}
			params, err := plugins.Check(b.Plugin, b.Version, Block, b.Params)
			if err != nil {
				add("%s: %s", where, err.Error())
				continue
			}
			out.Blocks = append(out.Blocks, BlockNode{Type: BlockPlugin, Plugin: b.Plugin, Version: b.Version, Params: params})
		default:
			add("%s: type must be paragraph or plugin", where)
		}
	}
	if nodes > limits.MaxNodes {
		add("at most %d nodes", limits.MaxNodes)
	}
	if runes > limits.MaxTextRunes {
		add("text is longer than %d characters", limits.MaxTextRunes)
	}
	if len(problems) > 0 {
		return Document{}, &Error{Problems: problems}
	}
	if encoded, err := json.Marshal(out); err != nil || len(encoded) > limits.MaxEncodedLen {
		return Document{}, &Error{Problems: []string{fmt.Sprintf("content is larger than %d bytes", limits.MaxEncodedLen)}}
	}
	return out, nil
}

func trim(content []Node) []Node {
	if len(content) > 0 && content[0].Type == NodeText {
		content[0].Text = strings.TrimLeft(content[0].Text, " \t\n")
		if content[0].Text == "" {
			content = content[1:]
		}
	}
	if k := len(content) - 1; k >= 0 && content[k].Type == NodeText {
		content[k].Text = strings.TrimRight(content[k].Text, " \t\n")
		if content[k].Text == "" {
			content = content[:k]
		}
	}
	return content
}

func Empty(doc Document) bool {
	return len(doc.Blocks) == 0
}

func IsPlain(doc Document) bool {
	for _, b := range doc.Blocks {
		if b.Type != BlockParagraph {
			return false
		}
		for _, n := range b.Content {
			if n.Type != NodeText || strings.Contains(n.Text, "\n") {
				return false
			}
		}
	}
	return true
}

func Plain(doc Document, plugins Plugins) string {
	lines := make([]string, 0, len(doc.Blocks))
	for _, b := range doc.Blocks {
		switch b.Type {
		case BlockParagraph:
			var sb strings.Builder
			for _, n := range b.Content {
				if n.Type == NodeText {
					sb.WriteString(n.Text)
				} else {
					sb.WriteString(plugins.Plain(n.Plugin, n.Params))
				}
			}
			lines = append(lines, sb.String())
		case BlockPlugin:
			if text := plugins.Plain(b.Plugin, b.Params); text != "" {
				lines = append(lines, text)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func Spoken(doc Document, plugins Plugins) (text, voice string) {
	parts := make([]string, 0, len(doc.Blocks))
	for _, b := range doc.Blocks {
		switch b.Type {
		case BlockParagraph:
			var sb strings.Builder
			for _, n := range b.Content {
				if n.Type == NodeText {
					sb.WriteString(n.Text)
				} else {
					sb.WriteString(plugins.Spoken(n.Plugin, n.Params))
				}
			}
			if s := strings.TrimSpace(sb.String()); s != "" {
				parts = append(parts, s)
			}
		case BlockPlugin:
			if voice == "" {
				voice = plugins.Voice(b.Plugin, b.Params)
			}
			if s := strings.TrimSpace(plugins.Spoken(b.Plugin, b.Params)); s != "" {
				parts = append(parts, s)
			}
		}
	}
	return strings.Join(parts, "\n"), voice
}

func Uses(doc Document) map[string]bool {
	used := map[string]bool{}
	for _, b := range doc.Blocks {
		if b.Type == BlockPlugin {
			used[b.Plugin] = true
		}
		for _, n := range b.Content {
			if n.Type == NodePlugin {
				used[n.Plugin] = true
			}
		}
	}
	return used
}

func Equal(a, b Document) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(ja) == string(jb)
}

func (d Document) MarshalJSON() ([]byte, error) {
	blocks := d.Blocks
	if blocks == nil {
		blocks = []BlockNode{}
	}
	return json.Marshal(struct {
		Blocks []BlockNode `json:"blocks"`
	}{blocks})
}
