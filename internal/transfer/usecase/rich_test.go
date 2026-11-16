package usecase_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
)

var formula = content.Document{Blocks: []content.BlockNode{{Type: content.BlockPlugin, Plugin: "math", Version: 1, Params: content.Params{"latex": "x^2"}}}}

func TestExportKeepsDocumentsOutsideCSV(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New(), Name: "Math"}
	card := usecase.Card{ID: uuid.New(), Title: "$x^2$", Content: "x squared", Front: formula, Back: content.FromText("x squared")}
	f.decks.EXPECT().Get(mock.Anything, testUser, deck.ID).Return(deck, nil).Twice()
	f.cards.EXPECT().List(mock.Anything, testUser, deck.ID).Return([]usecase.Card{card}, nil).Twice()

	jsonExport, err := f.svc.Export(context.Background(), testUser, deck.ID, usecase.JSON)
	require.NoError(t, err)
	var out bytes.Buffer
	require.NoError(t, jsonExport.Write(&out))
	var doc format.Document
	require.NoError(t, json.Unmarshal(out.Bytes(), &doc))
	require.Equal(t, "$x^2$", doc.Cards[0].Question)
	require.Equal(t, &formula, doc.Cards[0].Front)
	require.Nil(t, doc.Cards[0].Back)

	csvExport, err := f.svc.Export(context.Background(), testUser, deck.ID, usecase.CSV)
	require.NoError(t, err)
	out.Reset()
	require.NoError(t, csvExport.Write(&out))
	require.Contains(t, out.String(), "$x^2$")
	require.NotContains(t, out.String(), "blocks")
}

func TestImportJSONWithDocuments(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New(), Name: "Math"}
	f.decks.EXPECT().Create(mock.Anything, testUser, "Math", "").Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.MatchedBy(func(items []usecase.NewCard) bool {
		return len(items) == 1 && items[0].Front != nil && items[0].Front.Blocks[0].Plugin == "math" && items[0].Content == "x squared"
	})).Return(1, nil).Once()
	raw := `{"format":"mneme-deck","version":1,"deck":{"name":"Math"},"cards":[{"front":{"blocks":[{"type":"plugin","plugin":"math","version":1,"params":{"latex":"x^2"}}]},"answer":"x squared"}]}`

	got, err := f.svc.Import(context.Background(), testUser, usecase.JSON, []byte(raw), usecase.ImportOptions{})

	require.NoError(t, err)
	require.Equal(t, 1, got.Cards)
}

func TestImportRejectsUnknownDocumentFields(t *testing.T) {
	f := newFixture(t, 1)
	raw := `{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[{"front":{"blocks":[],"html":"<b>"},"answer":"a"}]}`

	_, err := f.svc.Import(context.Background(), testUser, usecase.JSON, []byte(raw), usecase.ImportOptions{})

	require.ErrorIs(t, err, format.ErrInvalid)
}

func TestEditorShowsDocumentsAndDetectsChanges(t *testing.T) {
	f := newDocFixture(t)
	f.keep.Front = formula
	f.edit.Front = content.FromText("edit")
	f.edit.Back = content.FromText("a")
	f.gone.Front, f.gone.Back = content.FromText("gone"), content.FromText("a")
	f.photo.Front, f.photo.Back = content.FromText("photo"), content.FromText("a")
	f.keep.Back = content.FromText("a")
	doc, version := f.current(t)
	require.Equal(t, &formula, doc.Cards[0].Front)
	require.Empty(t, doc.Cards[0].Question)
	require.Equal(t, "a", doc.Cards[0].Answer)
	require.Nil(t, doc.Cards[1].Front)

	richer := content.Document{Blocks: append(append([]content.BlockNode{}, formula.Blocks...), content.FromText("more").Blocks...)}
	doc.Cards[0].Front = &richer
	doc.Cards[1].Question = ""
	doc.Cards[1].Front = &formula
	f.state(1)

	plan, err := f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

	require.NoError(t, err)
	require.Equal(t, 2, plan.Updated)
	require.Equal(t, 2, plan.Unchanged)
}
