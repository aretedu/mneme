package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-drive/internal/files/usecase"
)

var ErrNotFound = errors.New("object not found")

type Config struct {
	Endpoint  string `env:"ENDPOINT,required,notEmpty"`
	AccessKey string `env:"ACCESS_KEY,required,notEmpty"`
	SecretKey string `env:"SECRET_KEY,required,notEmpty"`
	Bucket    string `env:"BUCKET,required,notEmpty"`
	Region    string `env:"REGION" envDefault:"us-east-1"`
	UseTLS    bool   `env:"USE_TLS" envDefault:"false"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.Endpoint) == "" || strings.Contains(c.Endpoint, "://") {
		errs = append(errs, errors.New("endpoint must be host:port without a scheme"))
	}
	if strings.TrimSpace(c.AccessKey) == "" || strings.TrimSpace(c.SecretKey) == "" {
		errs = append(errs, errors.New("access key and secret key are required"))
	}
	if len(c.Bucket) < 3 || len(c.Bucket) > 63 || strings.ToLower(c.Bucket) != c.Bucket {
		errs = append(errs, errors.New("bucket must be 3-63 lowercase characters"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("object store config: %w", err)
	}
	return nil
}

type Object struct {
	Size        int64
	ContentType string
}

type Store struct {
	client *minio.Client
	bucket string
	region string
}

func New(cfg Config) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure:    cfg.UseTLS,
		Region:    cfg.Region,
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	})
	if err != nil {
		return nil, fmt.Errorf("create object store client: %w", err)
	}
	return &Store{client: client, bucket: cfg.Bucket, region: cfg.Region}, nil
}

func (s *Store) EnsureBucket(ctx context.Context, attempts int, wait time.Duration) error {
	var lastErr error
	for attempt := range max(1, attempts) {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
		exists, err := s.client.BucketExists(ctx, s.bucket)
		if err == nil && exists {
			return nil
		}
		if err == nil {
			err = s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{Region: s.region})
			if err == nil {
				return nil
			}
		}
		lastErr = err
	}
	return fmt.Errorf("ensure bucket %s: %w", s.bucket, lastErr)
}

func (s *Store) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}
	return nil
}

func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, Object, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, Object{}, fmt.Errorf("get object %s: %w", key, err)
	}
	info, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, Object{}, ErrNotFound
		}
		return nil, Object{}, fmt.Errorf("stat object %s: %w", key, err)
	}
	return obj, Object{Size: info.Size, ContentType: info.ContentType}, nil
}

func (s *Store) Copy(ctx context.Context, src, dst string) error {
	_, err := s.client.CopyObject(ctx,
		minio.CopyDestOptions{Bucket: s.bucket, Object: dst},
		minio.CopySrcOptions{Bucket: s.bucket, Object: src},
	)
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("copy object %s to %s: %w", src, dst, err)
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}
	return nil
}

type Files struct {
	store *Store
}

func NewFiles(store *Store) Files {
	return Files{store: store}
}

func (f Files) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	return f.store.Put(ctx, key, r, size, contentType)
}

func (f Files) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	body, _, err := f.store.Get(ctx, key)
	if errors.Is(err, ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	return body, err
}

func (f Files) Copy(ctx context.Context, src, dst string) error {
	err := f.store.Copy(ctx, src, dst)
	if errors.Is(err, ErrNotFound) {
		return domain.ErrNotFound
	}
	return err
}

func (f Files) Delete(ctx context.Context, key string) error {
	return f.store.Delete(ctx, key)
}

var _ usecase.Store = Files{}
