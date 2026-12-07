package usecase_test

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
)

type docFixture struct {
	fixture

	deck  usecase.Deck
	keep  usecase.Card
	edit  usecase.Card
	gone  usecase.Card
	photo usecase.Card
}

func newDocFixture(t *testing.T) docFixture {
	t.Helper()
	f := docFixture{fixture: newFixture(t, 1)}
	f.deck = usecase.Deck{ID: uuid.New(), Name: "Words", Description: "d"}
	f.keep = usecase.Card{ID: uuid.New(), Title: "keep", Content: "a"}
	f.edit = usecase.Card{ID: uuid.New(), Title: "edit", Content: "a"}
	f.gone = usecase.Card{ID: uuid.New(), Title: "gone", Content: "a"}
	f.photo = usecase.Card{ID: uuid.New(), Title: "photo", Content: "a", ImageType: "image/jpeg", ImageFile: uuid.New()}

	return f
}

func (f docFixture) state(times int) {
	f.decks.EXPECT().Get(mock.Anything, testUser, f.deck.ID).Return(f.deck, nil).Times(times)
	f.cards.EXPECT().List(mock.Anything, testUser, f.deck.ID).Return([]usecase.Card{f.keep, f.edit, f.gone, f.photo}, nil).Times(times)
}

func (f docFixture) current(t *testing.T) (format.Document, string) {
	t.Helper()
	f.state(1)
	doc, err := f.svc.Document(context.Background(), testUser, f.deck.ID)
	require.NoError(t, err)

	var parsed format.Document
	require.NoError(t, json.Unmarshal(doc.Body, &parsed))

	return parsed, doc.Version
}

func encode(t *testing.T, doc format.Document) []byte {
	t.Helper()
	raw, err := json.Marshal(doc)
	require.NoError(t, err)

	return raw
}

func TestDocumentListsCardsWithIDsAndPhotos(t *testing.T) {
	f := newDocFixture(t)

	doc, version := f.current(t)

	require.Equal(t, "Words", doc.Deck.Name)
	require.Len(t, doc.Cards, 4)
	require.Equal(t, f.keep.ID.String(), doc.Cards[0].ID)
	require.Empty(t, doc.Cards[0].Image)
	require.Equal(t, f.photo.ImageFile.String(), doc.Cards[3].Image)
	require.Regexp(t, `^"[0-9a-f]{32}"$`, version)
}

func TestPlanDocument(t *testing.T) {
	f := newDocFixture(t)
	doc, version := f.current(t)
	doc.Deck.Name = "Renamed"
	doc.Cards[1].Answer = "changed"
	doc.Cards[3].Image = ""
	doc.Cards = append([]format.Card{doc.Cards[0], doc.Cards[1], doc.Cards[3]}, format.Card{Question: "new", Answer: "card"})
	f.state(1)

	plan, err := f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

	require.NoError(t, err)
	require.Equal(t, usecase.Plan{
		Renamed:       true,
		Created:       1,
		Updated:       1,
		Deleted:       []usecase.PlanCard{{ID: f.gone.ID, Question: "gone"}},
		ImagesRemoved: 1,
		Unchanged:     1,
	}, plan)
}

func TestApplyDocument(t *testing.T) {
	f := newDocFixture(t)
	doc, version := f.current(t)
	doc.Deck.Description = "new description"
	doc.Cards[1].Question = "edited"
	doc.Cards = append(doc.Cards[:2], format.Card{Question: "new", Answer: "card"})
	f.state(2)
	f.cards.EXPECT().Apply(mock.Anything, testUser, f.deck.ID, usecase.Changes{
		Create: []usecase.NewCard{{Title: "new", Content: "card"}},
		Update: []usecase.CardEdit{{ID: f.edit.ID, Title: "edited", Content: "a"}},
		Delete: []uuid.UUID{f.gone.ID, f.photo.ID},
	}).Return(nil).Once()
	f.decks.EXPECT().Update(mock.Anything, testUser, f.deck.ID, "Words", "new description").Return(f.deck, nil).Once()

	plan, after, err := f.svc.ApplyDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

	require.NoError(t, err)
	require.Equal(t, 2, len(plan.Deleted))
	require.True(t, plan.DescriptionChanged)
	require.NotEmpty(t, after.Version)
}

func TestApplyUnchangedDocumentWritesNothing(t *testing.T) {
	f := newDocFixture(t)
	doc, version := f.current(t)
	f.state(2)

	plan, _, err := f.svc.ApplyDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

	require.NoError(t, err)
	require.True(t, plan.Empty())
	require.Equal(t, 4, plan.Unchanged)
}

func TestDocumentVersionChecks(t *testing.T) {
	f := newDocFixture(t)
	doc, _ := f.current(t)

	_, err := f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), "")
	require.ErrorIs(t, err, usecase.ErrNoVersion)

	f.state(1)
	_, err = f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), `"stale"`)
	require.ErrorIs(t, err, usecase.ErrStale)
}

func TestDocumentRejectsForeignIDsAndSwappedPhotos(t *testing.T) {
	tests := map[string]func(doc *format.Document){
		"foreign id": func(doc *format.Document) { doc.Cards[0].ID = uuid.New().String() },
		"bad photo":  func(doc *format.Document) { doc.Cards[0].Image = "file:///etc/passwd" },
		"empty question": func(doc *format.Document) {
			doc.Cards[0].Question = ""
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			f := newDocFixture(t)
			doc, version := f.current(t)
			mutate(&doc)
			f.state(1)

			_, err := f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

			require.ErrorIs(t, err, format.ErrInvalid)
		})
	}
}

func TestApplyDocumentAttachesPhotos(t *testing.T) {
	f := newDocFixture(t)
	doc, version := f.current(t)
	library := uuid.New()
	doc.Cards[0].Image = "https://example.com/keep.png"
	doc.Cards[3].Image = library.String()
	doc.Cards = append(doc.Cards, format.Card{Question: "new", Answer: "card", Image: "https://example.com/new.png"})
	f.state(2)
	f.images.EXPECT().Download(mock.Anything, "https://example.com/keep.png").Return([]byte("png"), nil).Once()
	f.images.EXPECT().Download(mock.Anything, "https://example.com/new.png").Return([]byte("png"), nil).Once()
	f.images.EXPECT().OpenLibrary(mock.Anything, testUser, library).Return(io.NopCloser(strings.NewReader("jpeg")), nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Times(3)
	f.cards.EXPECT().Apply(mock.Anything, testUser, f.deck.ID, usecase.Changes{
		Create: []usecase.NewCard{{Title: "new", Content: "card", Image: &picture}},
		Images: []usecase.CardPicture{{CardID: f.keep.ID, Picture: picture}, {CardID: f.photo.ID, Picture: picture}},
	}).Return(nil).Once()

	plan, _, err := f.svc.ApplyDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

	require.NoError(t, err)
	require.Equal(t, 3, plan.ImagesAdded)
	require.Equal(t, 1, plan.Created)
	require.Equal(t, 2, plan.Unchanged)
}

func TestPlanDocumentDoesNotDownload(t *testing.T) {
	f := newDocFixture(t)
	doc, version := f.current(t)
	doc.Cards[0].Image = "https://example.com/keep.png"
	f.state(1)

	plan, err := f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, encode(t, doc), version)

	require.NoError(t, err)
	require.Equal(t, 1, plan.ImagesAdded)
}

func TestDocumentRejectsUnknownJSONFields(t *testing.T) {
	f := newDocFixture(t)
	_, version := f.current(t)
	f.state(1)

	_, err := f.svc.PlanDocument(context.Background(), testUser, f.deck.ID, []byte(`{"format":"mneme-deck","version":1,"deck":{"name":"x"},"cards":[],"script":"x"}`), version)

	require.ErrorIs(t, err, format.ErrInvalid)
}
