package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/cards/transfer/format"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase"
	"github.com/aretedu/mneme/internal/cards/transfer/usecase/mocks"
)

var (
	testUser = uuid.New()
	errBoom  = errors.New("boom")
	picture  = usecase.Picture{Data: []byte("jpeg"), ContentType: "image/jpeg", Width: 2, Height: 2}
)

type fixture struct {
	svc    *usecase.Service
	decks  *mocks.MockDecks
	cards  *mocks.MockCards
	images *mocks.MockImages
	review *mocks.MockReviewSettings
}

func newFixture(t *testing.T, concurrency int) fixture {
	t.Helper()
	decks := mocks.NewMockDecks(t)
	cards := mocks.NewMockCards(t)
	images := mocks.NewMockImages(t)
	review := mocks.NewMockReviewSettings(t)
	svc := usecase.NewService(decks, cards, images, review, format.DefaultLimits(), concurrency, 50*time.Millisecond)

	return fixture{svc: svc, decks: decks, cards: cards, images: images, review: review}
}

func deckJSON(cards string) []byte {
	return []byte(`{"format":"mneme-deck","version":1,"deck":{"name":"Words","description":"d"},"cards":[` + cards + `]}`)
}

func TestImportCreatesDeckInFolder(t *testing.T) {
	f := newFixture(t, 1)
	folder := uuid.New()
	deck := usecase.Deck{ID: uuid.New(), Name: "Renamed"}
	f.decks.EXPECT().Create(mock.Anything, testUser, "Renamed", "d", &folder).Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, []usecase.NewCard{{Title: "a", Content: "b"}, {Title: "c", Content: "d"}}).Return(2, nil).Once()

	got, err := f.svc.Import(context.Background(), testUser, deckJSON(`{"id":"x","question":"a","answer":"b"},{"question":"c","answer":"d"}`), usecase.ImportOptions{Name: " Renamed ", FolderID: &folder})

	require.NoError(t, err)
	require.Equal(t, usecase.Imported{DeckID: deck.ID, Cards: 2, Created: true}, got)
}

func TestImportUsesDeckNameFromFile(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New()}
	f.decks.EXPECT().Create(mock.Anything, testUser, "Words", "d", (*uuid.UUID)(nil)).Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).Return(1, nil).Once()

	_, err := f.svc.Import(context.Background(), testUser, deckJSON(`{"question":"a","answer":"b"}`), usecase.ImportOptions{})

	require.NoError(t, err)
}

func TestImportIntoExistingDeck(t *testing.T) {
	f := newFixture(t, 1)
	target := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, target).Return(usecase.Deck{ID: target}, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, target, mock.Anything).Return(1, nil).Once()

	got, err := f.svc.Import(context.Background(), testUser, deckJSON(`{"question":"Q","answer":"A"}`), usecase.ImportOptions{DeckID: &target})

	require.NoError(t, err)
	require.False(t, got.Created)
}

func TestImportIntoForeignDeckDownloadsNothing(t *testing.T) {
	f := newFixture(t, 1)
	target := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, target).Return(usecase.Deck{}, usecase.ErrNotFound).Once()

	_, err := f.svc.Import(context.Background(), testUser, deckJSON(`{"question":"q","answer":"a","image":"https://example.com/a.png"}`), usecase.ImportOptions{DeckID: &target})

	require.ErrorIs(t, err, usecase.ErrNotFound)
}

func TestImportRejectsInvalidFilesBeforeTouchingAnything(t *testing.T) {
	f := newFixture(t, 1)

	_, err := f.svc.Import(context.Background(), testUser, []byte("question,answer\na,b\n"), usecase.ImportOptions{})
	require.ErrorIs(t, err, format.ErrInvalid)

	_, err = f.svc.Import(context.Background(), testUser, deckJSON(`{"question":"q","answer":" "}`), usecase.ImportOptions{})
	require.ErrorContains(t, err, "card 1: answer is empty")

	_, err = f.svc.Import(context.Background(), testUser, deckJSON(`{"question":"q","answer":"a","image":"http://example.com/a.png"}`), usecase.ImportOptions{})
	require.ErrorContains(t, err, "card 1: image must be a library file id or a public https link")
}

func TestImportRollsBackNewDeck(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New()}
	f.decks.EXPECT().Create(mock.Anything, testUser, "Imported deck", "", (*uuid.UUID)(nil)).Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).Return(0, errBoom).Once()
	f.decks.EXPECT().Delete(mock.Anything, testUser, deck.ID).Return(nil).Once()

	_, err := f.svc.Import(context.Background(), testUser, []byte(`{"format":"mneme-deck","version":1,"deck":{"name":""},"cards":[{"question":"a","answer":"b"}]}`), usecase.ImportOptions{})

	require.ErrorIs(t, err, errBoom)
}

func TestImportResolvesEachImageOnce(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New()}
	file := uuid.New()
	f.images.EXPECT().Download(mock.Anything, "https://example.com/a.png").Return([]byte("raw-png"), nil).Once()
	f.images.EXPECT().OpenLibrary(mock.Anything, testUser, file).Return(io.NopCloser(strings.NewReader("raw-jpeg")), nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Twice()
	f.decks.EXPECT().Create(mock.Anything, testUser, "Words", "d", (*uuid.UUID)(nil)).Return(deck, nil).Once()

	var created []usecase.NewCard
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).
		Run(func(_ context.Context, _, _ uuid.UUID, items []usecase.NewCard) { created = items }).Return(4, nil).Once()

	_, err := f.svc.Import(context.Background(), testUser, deckJSON(`
		{"question":"1","answer":"a","image":"https://example.com/a.png"},
		{"question":"2","answer":"b","image":"https://example.com/a.png"},
		{"question":"3","answer":"c","image":"`+file.String()+`"},
		{"question":"4","answer":"d"}`), usecase.ImportOptions{})

	require.NoError(t, err)
	require.Equal(t, &picture, created[0].Image)
	require.Equal(t, &picture, created[1].Image)
	require.Equal(t, &picture, created[2].Image)
	require.Nil(t, created[3].Image)
}

func TestImportReportsImageProblemsPerCard(t *testing.T) {
	f := newFixture(t, 1)
	file := uuid.New()
	f.images.EXPECT().Download(mock.Anything, "https://example.com/evil.svg").Return([]byte("<svg onload=alert(1)>"), nil).Once()
	f.images.EXPECT().Normalize(mock.Anything).Return(usecase.Picture{}, &usecase.ImageProblemError{Message: "unsupported image format"}).Once()
	f.images.EXPECT().OpenLibrary(mock.Anything, testUser, file).Return(nil, &usecase.ImageProblemError{Message: "the file is not in your library"}).Once()

	_, err := f.svc.Import(context.Background(), testUser, deckJSON(`
		{"question":"1","answer":"a","image":"https://example.com/evil.svg"},
		{"question":"2","answer":"b","image":"`+file.String()+`"}`), usecase.ImportOptions{})

	require.ErrorIs(t, err, format.ErrInvalid)
	require.ErrorContains(t, err, "card 1: image https://example.com/evil.svg: unsupported image format")
	require.ErrorContains(t, err, "card 2: image "+file.String()+": the file is not in your library")
}

func TestImportFailsOnInfrastructureErrors(t *testing.T) {
	f := newFixture(t, 1)
	f.images.EXPECT().Download(mock.Anything, "https://example.com/a.png").Return(nil, errBoom).Once()

	_, err := f.svc.Import(context.Background(), testUser, deckJSON(`{"question":"1","answer":"a","image":"https://example.com/a.png"}`), usecase.ImportOptions{})

	require.ErrorIs(t, err, errBoom)
	require.NotErrorIs(t, err, format.ErrInvalid)
}

func TestImportIsBoundedWhenBusy(t *testing.T) {
	f := newFixture(t, 1)
	started := make(chan struct{})
	release := make(chan struct{})
	deck := usecase.Deck{ID: uuid.New()}
	f.decks.EXPECT().Create(mock.Anything, testUser, mock.Anything, mock.Anything, mock.Anything).Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).
		Run(func(context.Context, uuid.UUID, uuid.UUID, []usecase.NewCard) {
			close(started)
			<-release
		}).Return(1, nil).Once()
	done := make(chan error, 1)

	raw := deckJSON(`{"question":"a","answer":"b"}`)
	go func() {
		_, err := f.svc.Import(context.Background(), testUser, raw, usecase.ImportOptions{})
		done <- err
	}()
	<-started

	_, err := f.svc.Import(context.Background(), testUser, raw, usecase.ImportOptions{})

	require.ErrorIs(t, err, usecase.ErrBusy)
	close(release)
	require.NoError(t, <-done)
}

func TestExport(t *testing.T) {
	f := newFixture(t, 1)
	deckID := uuid.New()
	file := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, deckID).Return(usecase.Deck{ID: deckID, Name: "Англійська / B2: verbs!", Description: "d"}, nil).Once()
	f.cards.EXPECT().List(mock.Anything, testUser, deckID).Return([]usecase.Card{
		{ID: uuid.New(), Title: "=1+1", Content: "two", ImageType: "image/png", ImageFile: file},
		{ID: uuid.New(), Title: "Q", Content: "A"},
	}, nil).Once()

	export, err := f.svc.Export(context.Background(), testUser, deckID)
	require.NoError(t, err)

	var buf bytes.Buffer
	require.NoError(t, export.Write(&buf))

	require.Equal(t, "англійська-b2-verbs.json", export.Filename)
	require.Equal(t, "application/json", export.ContentType)
	doc, err := format.ParseJSON(buf.Bytes(), format.DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, "=1+1", doc.Cards[0].Question)
	require.Equal(t, file.String(), doc.Cards[0].Image)
	require.Empty(t, doc.Cards[0].ID)
	require.Empty(t, doc.Cards[1].Image)
}

func TestExportOfForeignDeck(t *testing.T) {
	f := newFixture(t, 1)
	id := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, id).Return(usecase.Deck{}, usecase.ErrNotFound).Once()

	_, err := f.svc.Export(context.Background(), testUser, id)

	require.ErrorIs(t, err, usecase.ErrNotFound)
}

func TestExportFilenameFallback(t *testing.T) {
	f := newFixture(t, 1)
	id := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, id).Return(usecase.Deck{ID: id, Name: "../../..//"}, nil).Once()
	f.cards.EXPECT().List(mock.Anything, testUser, id).Return(nil, nil).Once()

	export, err := f.svc.Export(context.Background(), testUser, id)

	require.NoError(t, err)
	require.Equal(t, "deck.json", export.Filename)
}
