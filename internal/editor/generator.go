package editor

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/aretedu/mneme-ai"
)

const truncatedReply = "Документ завеликий, щоб змінити його за один раз. Попросіть менші зміни або розбийте колоду."

var answerSchema = ai.Schema{
	Type: "object",
	Properties: map[string]ai.Schema{
		"reply":    {Type: "string"},
		"document": {Type: "string", Nullable: true},
	},
	Required: []string{"reply", "document"},
}

type generatorModel struct {
	gen       ai.Generator
	maxTokens int
}

func FromGenerator(gen ai.Generator, maxTokens int) Model {
	return generatorModel{gen: gen, maxTokens: maxTokens}
}

func (g generatorModel) Generate(ctx context.Context, system string, turns []Turn) (Answer, error) {
	prompt := ai.Prompt{System: system, Schema: &answerSchema, MaxTokens: g.maxTokens, Temperature: 0.3}
	for _, t := range turns {
		role := ai.RoleUser
		if t.Role == RoleModel {
			role = ai.RoleAssistant
		}
		prompt.Turns = append(prompt.Turns, ai.Turn{Role: role, Text: t.Text})
	}
	out, err := g.gen.Generate(ctx, prompt)
	switch {
	case errors.Is(err, ai.ErrBusy):
		return Answer{}, ErrBusy
	case errors.Is(err, ai.ErrRefused), errors.Is(err, ai.ErrUnusable):
		return Answer{}, ErrModel
	case err != nil:
		return Answer{}, err
	}
	if out.Truncated {
		return Answer{Reply: truncatedReply}, nil
	}
	var parsed struct {
		Reply    string  `json:"reply"`
		Document *string `json:"document"`
	}
	if err := json.Unmarshal([]byte(out.Text), &parsed); err != nil {
		return Answer{}, ErrModel
	}
	answer := Answer{Reply: parsed.Reply}
	if parsed.Document != nil {
		answer.Document = *parsed.Document
	}
	return answer, nil
}
