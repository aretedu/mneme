package objectstore_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/kit/objectstore"
)

func TestValidate(t *testing.T) {
	valid := objectstore.Config{Endpoint: "rustfs:9000", AccessKey: "a", SecretKey: "b", Bucket: "mneme-drive"}
	require.NoError(t, valid.Validate())

	keyless := objectstore.Config{Endpoint: "s3.eu-central-1.amazonaws.com", Bucket: "mneme-drive", UseTLS: true}
	require.NoError(t, keyless.Validate())

	tests := map[string]func(*objectstore.Config){
		"scheme":  func(c *objectstore.Config) { c.Endpoint = "http://rustfs:9000" },
		"keys":    func(c *objectstore.Config) { c.SecretKey = " " },
		"access":  func(c *objectstore.Config) { c.AccessKey = "" },
		"bucket":  func(c *objectstore.Config) { c.Bucket = "Cards" },
		"short":   func(c *objectstore.Config) { c.Bucket = "ab" },
		"missing": func(c *objectstore.Config) { c.Endpoint = "" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := valid
			mutate(&cfg)

			err := cfg.Validate()

			require.ErrorContains(t, err, "object store config")
			require.NotContains(t, err.Error(), cfg.SecretKey+"\"")
		})
	}
}

func TestNewWithoutKeysUsesDefaultCredentials(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "FROMENV")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "from-env-secret")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent")

	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	store, err := objectstore.New(context.Background(), objectstore.Config{
		Endpoint: strings.TrimPrefix(server.URL, "http://"),
		Bucket:   "mneme-drive",
		Region:   "eu-central-1",
	})
	require.NoError(t, err)

	require.NoError(t, store.EnsureBucket(context.Background(), 1, 0))
	require.Contains(t, authorization, "Credential=FROMENV/")
	require.Contains(t, authorization, "/eu-central-1/s3/")
}

func TestStoreAgainstS3(t *testing.T) {
	endpoint := os.Getenv("MNEME_KIT_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("MNEME_KIT_TEST_S3_ENDPOINT is not set")
	}

	store, err := objectstore.New(context.Background(), objectstore.Config{
		Endpoint:  endpoint,
		AccessKey: os.Getenv("MNEME_KIT_TEST_S3_ACCESS_KEY"),
		SecretKey: os.Getenv("MNEME_KIT_TEST_S3_SECRET_KEY"),
		Bucket:    "kit-test-" + strings.ReplaceAll(uuid.NewV7().String(), "-", "")[:20],
	})
	require.NoError(t, err)
	ctx := context.Background()
	require.NoError(t, store.EnsureBucket(ctx, 10, 500*time.Millisecond))
	require.NoError(t, store.EnsureBucket(ctx, 1, 0))

	require.NoError(t, store.Put(ctx, "a/b.txt", bytes.NewReader([]byte("hello")), 5, "text/plain"))
	r, info, err := store.Get(ctx, "a/b.txt")
	require.NoError(t, err)
	body, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	require.Equal(t, "hello", string(body))
	require.Equal(t, objectstore.Object{Size: 5, ContentType: "text/plain"}, info)

	require.NoError(t, store.Put(ctx, "stream.txt", io.MultiReader(strings.NewReader("stre"), strings.NewReader("am")), 6, "text/plain"))
	r, _, err = store.Get(ctx, "stream.txt")
	require.NoError(t, err)
	body, err = io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	require.Equal(t, "stream", string(body))
	require.NoError(t, store.Delete(ctx, "stream.txt"))

	require.NoError(t, store.Copy(ctx, "a/b.txt", "c.txt"))
	require.NoError(t, store.Copy(ctx, "a/b.txt", "d e/ф.txt"))
	r, info, err = store.Get(ctx, "d e/ф.txt")
	require.NoError(t, err)
	require.NoError(t, r.Close())
	require.Equal(t, int64(5), info.Size)
	require.NoError(t, store.Delete(ctx, "d e/ф.txt"))
	require.ErrorIs(t, store.Copy(ctx, "missing", "x"), objectstore.ErrNotFound)

	require.NoError(t, store.Delete(ctx, "a/b.txt"))
	require.NoError(t, store.Delete(ctx, "a/b.txt"))
	_, _, err = store.Get(ctx, "a/b.txt")
	require.ErrorIs(t, err, objectstore.ErrNotFound)

	_, _, err = store.Get(ctx, "never/existed")
	require.ErrorIs(t, err, objectstore.ErrNotFound)

	r, _, err = store.Get(ctx, "c.txt")
	require.NoError(t, err)
	require.NoError(t, r.Close())
	require.NoError(t, store.Delete(ctx, "c.txt"))
}
