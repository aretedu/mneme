package usecase_test

import (
	"archive/zip"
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

	"github.com/aretedu/mneme-cards/internal/transfer/format"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase"
	"github.com/aretedu/mneme-cards/internal/transfer/usecase/mocks"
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
}

func newFixture(t *testing.T, concurrency int) fixture {
	t.Helper()
	decks := mocks.NewMockDecks(t)
	cards := mocks.NewMockCards(t)
	images := mocks.NewMockImages(t)
	svc := usecase.NewService(decks, cards, images, format.DefaultLimits(), concurrency, 50*time.Millisecond)
	return fixture{svc: svc, decks: decks, cards: cards, images: images}
}

func TestImportCSVCreatesNamedDeck(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New(), Name: "Words"}
	f.decks.EXPECT().Create(mock.Anything, testUser, "Words", "").Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, []usecase.NewCard{{Title: "a", Content: "b"}, {Title: "c", Content: "d"}}).Return(2, nil).Once()

	got, err := f.svc.Import(context.Background(), testUser, usecase.CSV, []byte("question,answer\na,b\nc,d\n"), usecase.ImportOptions{Name: " Words "})

	require.NoError(t, err)
	require.Equal(t, usecase.Imported{DeckID: deck.ID, Cards: 2, Created: true}, got)
}

func TestImportJSONIntoExistingDeck(t *testing.T) {
	f := newFixture(t, 1)
	target := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, target).Return(usecase.Deck{ID: target}, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, target, mock.Anything).Return(1, nil).Once()
	raw := `{"format":"mneme-deck","version":1,"deck":{"name":"Ignored"},"cards":[{"question":"Q","answer":"A"}]}`

	got, err := f.svc.Import(context.Background(), testUser, usecase.JSON, []byte(raw), usecase.ImportOptions{DeckID: &target})

	require.NoError(t, err)
	require.False(t, got.Created)
}

func TestImportIntoForeignDeck(t *testing.T) {
	f := newFixture(t, 1)
	target := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, target).Return(usecase.Deck{}, usecase.ErrNotFound).Once()

	_, err := f.svc.Import(context.Background(), testUser, usecase.CSV, []byte("a,b\n"), usecase.ImportOptions{DeckID: &target})

	require.ErrorIs(t, err, usecase.ErrNotFound)
	f.cards.AssertNotCalled(t, "CreateMany", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestImportRejectsInvalidFilesBeforeTouchingAnything(t *testing.T) {
	f := newFixture(t, 1)

	_, err := f.svc.Import(context.Background(), testUser, usecase.YAML, []byte("a: &x 1\nb: *x\n"), usecase.ImportOptions{})
	require.ErrorIs(t, err, format.ErrInvalid)

	_, err = f.svc.Import(context.Background(), testUser, usecase.CSV, []byte("q,\n"), usecase.ImportOptions{})
	require.ErrorContains(t, err, "card 1: answer is empty")

	f.decks.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestImportRollsBackNewDeck(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New()}
	f.decks.EXPECT().Create(mock.Anything, testUser, "Imported deck", "").Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).Return(0, errBoom).Once()
	f.decks.EXPECT().Delete(mock.Anything, testUser, deck.ID).Return(nil).Once()

	_, err := f.svc.Import(context.Background(), testUser, usecase.TSV, []byte("a\tb\n"), usecase.ImportOptions{})

	require.ErrorIs(t, err, errBoom)
}

func archive(t *testing.T, deckJSON string, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	entry, err := w.Create("deck.json")
	require.NoError(t, err)
	_, err = entry.Write([]byte(deckJSON))
	require.NoError(t, err)
	for name, body := range files {
		e, err := w.Create(name)
		require.NoError(t, err)
		_, err = e.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	return buf.Bytes()
}

func TestImportZipNormalizesEachImageOnce(t *testing.T) {
	f := newFixture(t, 1)
	deck := usecase.Deck{ID: uuid.New()}
	raw := archive(t, `{"format":"mneme-deck","version":1,"deck":{"name":"Pics","description":"d"},"cards":[
		{"question":"1","answer":"a","image":"images/a.png"},
		{"question":"2","answer":"b","image":"images/a.png"},
		{"question":"3","answer":"c"}]}`, map[string]string{"images/a.png": "raw-png"})
	f.images.EXPECT().Normalize(mock.Anything).Return(picture, nil).Once()
	f.decks.EXPECT().Create(mock.Anything, testUser, "Pics", "d").Return(deck, nil).Once()
	var created []usecase.NewCard
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).
		Run(func(_ context.Context, _ uuid.UUID, _ uuid.UUID, items []usecase.NewCard) { created = items }).Return(3, nil).Once()

	_, err := f.svc.Import(context.Background(), testUser, usecase.ZIP, raw, usecase.ImportOptions{})

	require.NoError(t, err)
	require.Equal(t, &picture, created[0].Image)
	require.Equal(t, &picture, created[1].Image)
	require.Nil(t, created[2].Image)
}

func TestImportZipReportsRejectedImages(t *testing.T) {
	f := newFixture(t, 1)
	raw := archive(t, `{"format":"mneme-deck","version":1,"deck":{"name":"Pics"},"cards":[
		{"question":"1","answer":"a","image":"images/evil.png"}]}`, map[string]string{"images/evil.png": "<svg onload=alert(1)>"})
	f.images.EXPECT().Normalize(mock.Anything).Return(usecase.Picture{}, errors.New("unsupported image format")).Once()

	_, err := f.svc.Import(context.Background(), testUser, usecase.ZIP, raw, usecase.ImportOptions{})

	require.ErrorIs(t, err, format.ErrInvalid)
	require.ErrorContains(t, err, "card 1: unsupported image format")
	f.decks.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestImportIsBoundedWhenBusy(t *testing.T) {
	f := newFixture(t, 1)
	started := make(chan struct{})
	release := make(chan struct{})
	deck := usecase.Deck{ID: uuid.New()}
	f.decks.EXPECT().Create(mock.Anything, testUser, mock.Anything, mock.Anything).Return(deck, nil).Once()
	f.cards.EXPECT().CreateMany(mock.Anything, testUser, deck.ID, mock.Anything).
		Run(func(context.Context, uuid.UUID, uuid.UUID, []usecase.NewCard) {
			close(started)
			<-release
		}).Return(1, nil).Once()
	done := make(chan error, 1)
	go func() {
		_, err := f.svc.Import(context.Background(), testUser, usecase.CSV, []byte("a,b\n"), usecase.ImportOptions{})
		done <- err
	}()
	<-started

	_, err := f.svc.Import(context.Background(), testUser, usecase.CSV, []byte("a,b\n"), usecase.ImportOptions{})

	require.ErrorIs(t, err, usecase.ErrBusy)
	close(release)
	require.NoError(t, <-done)
}

func TestExport(t *testing.T) {
	deckID := uuid.New()
	deck := usecase.Deck{ID: deckID, Name: "Англійська / B2: verbs!", Description: "d"}
	withImage := uuid.New()
	cards := []usecase.Card{{ID: withImage, Title: "=1+1", Content: "two", ImageType: "image/png"}, {ID: uuid.New(), Title: "Q", Content: "A"}}

	for _, tt := range []struct {
		format      usecase.Format
		filename    string
		contentType string
		check       func(t *testing.T, body []byte)
	}{
		{usecase.CSV, "англійська-b2-verbs.csv", "text/csv; charset=utf-8", func(t *testing.T, body []byte) {
			require.Contains(t, string(body), "'=1+1,two")
		}},
		{usecase.TSV, "англійська-b2-verbs.tsv", "text/tab-separated-values; charset=utf-8", func(t *testing.T, body []byte) {
			require.Contains(t, string(body), "question\tanswer")
		}},
		{usecase.JSON, "англійська-b2-verbs.json", "application/json", func(t *testing.T, body []byte) {
			doc, err := format.ParseJSON(body, format.DefaultLimits())
			require.NoError(t, err)
			require.Equal(t, "=1+1", doc.Cards[0].Question)
			require.Empty(t, doc.Cards[0].Image)
		}},
		{usecase.YAML, "англійська-b2-verbs.yaml", "application/yaml", func(t *testing.T, body []byte) {
			doc, err := format.ParseYAML(body, format.DefaultLimits())
			require.NoError(t, err)
			require.Len(t, doc.Cards, 2)
		}},
		{usecase.ZIP, "англійська-b2-verbs.zip", "application/zip", func(t *testing.T, body []byte) {
			got, err := format.ReadArchive(body, format.DefaultLimits())
			require.NoError(t, err)
			require.Equal(t, "images/0001.png", got.Document.Cards[0].Image)
			require.Equal(t, []byte("png-bytes"), got.Images["images/0001.png"])
		}},
	} {
		t.Run(string(tt.format), func(t *testing.T) {
			f := newFixture(t, 1)
			f.decks.EXPECT().Get(mock.Anything, testUser, deckID).Return(deck, nil).Once()
			f.cards.EXPECT().List(mock.Anything, testUser, deckID).Return(cards, nil).Once()
			if tt.format == usecase.ZIP {
				f.cards.EXPECT().OpenImage(mock.Anything, testUser, withImage).Return(io.NopCloser(strings.NewReader("png-bytes")), nil).Once()
			}

			export, err := f.svc.Export(context.Background(), testUser, deckID, tt.format)
			require.NoError(t, err)
			var buf bytes.Buffer
			require.NoError(t, export.Write(&buf))

			require.Equal(t, tt.filename, export.Filename)
			require.Equal(t, tt.contentType, export.ContentType)
			tt.check(t, buf.Bytes())
		})
	}
}

func TestExportOfForeignDeck(t *testing.T) {
	f := newFixture(t, 1)
	id := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, id).Return(usecase.Deck{}, usecase.ErrNotFound).Once()

	_, err := f.svc.Export(context.Background(), testUser, id, usecase.JSON)

	require.ErrorIs(t, err, usecase.ErrNotFound)
}

func TestExportFilenameFallback(t *testing.T) {
	f := newFixture(t, 1)
	id := uuid.New()
	f.decks.EXPECT().Get(mock.Anything, testUser, id).Return(usecase.Deck{ID: id, Name: "../../..//"}, nil).Once()
	f.cards.EXPECT().List(mock.Anything, testUser, id).Return(nil, nil).Once()

	export, err := f.svc.Export(context.Background(), testUser, id, usecase.CSV)

	require.NoError(t, err)
	require.Equal(t, "deck.csv", export.Filename)
}

func TestParseFormat(t *testing.T) {
	for _, raw := range []string{"csv", "tsv", "json", "yaml", "zip"} {
		got, err := usecase.ParseFormat(raw)
		require.NoError(t, err)
		require.Equal(t, usecase.Format(raw), got)
	}
	got, err := usecase.ParseFormat("yml")
	require.NoError(t, err)
	require.Equal(t, usecase.YAML, got)
	_, err = usecase.ParseFormat("apkg")
	require.ErrorIs(t, err, usecase.ErrUnsupported)
}
