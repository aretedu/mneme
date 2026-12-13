package rest

import (
	"time"
	"uuid"

	"github.com/aretedu/mneme-poetry/internal/poems/domain"
)

type poemRequest struct {
	Title      string     `json:"title"`
	Author     string     `json:"author"`
	Authorship string     `json:"authorship"`
	Language   string     `json:"language"`
	Source     string     `json:"source"`
	Text       string     `json:"text"`
	Voice      string     `json:"voice"`
	FolderID   *uuid.UUID `json:"folderId"`
	Version    *int       `json:"version"`
	AutoStress bool       `json:"autoStress"`
}

func (r poemRequest) input() domain.Input {
	return domain.Input{
		Title: r.Title, Author: r.Author, Authorship: r.Authorship, Language: r.Language,
		Source: r.Source, Text: r.Text, Voice: r.Voice,
	}
}

type moveRequest struct {
	FolderID *uuid.UUID `json:"folderId"`
}

type folderRequest struct {
	Name     string     `json:"name"`
	ParentID *uuid.UUID `json:"parentId"`
}

type summaryResponse struct {
	ID         uuid.UUID  `json:"id"`
	FolderID   *uuid.UUID `json:"folderId"`
	Title      string     `json:"title"`
	Author     string     `json:"author"`
	Authorship string     `json:"authorship"`
	Language   string     `json:"language"`
	Source     string     `json:"source"`
	Voice      string     `json:"voice"`
	FirstLine  string     `json:"firstLine"`
	Stanzas    int        `json:"stanzas"`
	Lines      int        `json:"lines"`
	Version    int        `json:"version"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

type poemResponse struct {
	summaryResponse

	Text       string   `json:"text"`
	StanzaKeys []string `json:"stanzaKeys"`
}

type folderResponse struct {
	ID        uuid.UUID  `json:"id"`
	ParentID  *uuid.UUID `json:"parentId"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

func toSummary(p domain.Poem) summaryResponse {
	return summaryResponse{
		ID:         p.ID,
		FolderID:   p.FolderID,
		Title:      p.Title,
		Author:     p.Author,
		Authorship: string(p.Authorship),
		Language:   p.Language,
		Source:     p.Source,
		Voice:      p.Voice,
		FirstLine:  p.FirstLine,
		Stanzas:    p.Stanzas,
		Lines:      p.Lines,
		Version:    p.Version,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

func toPoem(p domain.Poem) poemResponse {
	parsed := p.Verse()

	keys := make([]string, 0, len(parsed.Stanzas))
	for _, s := range parsed.Stanzas {
		keys = append(keys, s.Key)
	}

	return poemResponse{summaryResponse: toSummary(p), Text: p.Text, StanzaKeys: keys}
}

func toFolder(f domain.Folder) folderResponse {
	return folderResponse{ID: f.ID, ParentID: f.ParentID, Name: f.Name, CreatedAt: f.CreatedAt, UpdatedAt: f.UpdatedAt}
}
