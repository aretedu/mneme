package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var ErrNotFound = errors.New("object not found")

const defaultRegion = "us-east-1"

type Config struct {
	Endpoint      string `env:"ENDPOINT,required,notEmpty"`
	AccessKey     string `env:"ACCESS_KEY"`
	SecretKey     string `env:"SECRET_KEY"`
	Bucket        string `env:"BUCKET,required,notEmpty"`
	Region        string `env:"REGION" envDefault:"us-east-1"`
	UseTLS        bool   `env:"USE_TLS" envDefault:"false"`
	VirtualHosted bool   `env:"VIRTUAL_HOSTED" envDefault:"false"`
}

func (c Config) Validate() error {
	var errs []error
	if strings.TrimSpace(c.Endpoint) == "" || strings.Contains(c.Endpoint, "://") {
		errs = append(errs, errors.New("endpoint must be host:port without a scheme"))
	}

	if (strings.TrimSpace(c.AccessKey) == "") != (strings.TrimSpace(c.SecretKey) == "") {
		errs = append(errs, errors.New("set both access and secret key, or neither for the default AWS credentials"))
	}

	if len(c.Bucket) < 3 || len(c.Bucket) > 63 || strings.ToLower(c.Bucket) != c.Bucket {
		errs = append(errs, errors.New("bucket must be 3-63 lowercase characters"))
	}

	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("object store config: %w", err)
	}

	return nil
}

func (c Config) credentials(ctx context.Context) (aws.CredentialsProvider, error) {
	if strings.TrimSpace(c.AccessKey) != "" {
		static := aws.Credentials{AccessKeyID: c.AccessKey, SecretAccessKey: c.SecretKey, Source: "mneme-config"}

		return aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) { return static, nil }), nil
	}

	shared, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(c.Region))
	if err != nil {
		return nil, fmt.Errorf("load default aws credentials: %w", err)
	}

	return shared.Credentials, nil
}

func (c Config) url() string {
	if c.UseTLS {
		return "https://" + c.Endpoint
	}

	return "http://" + c.Endpoint
}

type Object struct {
	Size        int64
	ContentType string
}

type Store struct {
	client *s3.Client
	bucket string
	region string
}

func New(ctx context.Context, cfg Config) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	if strings.TrimSpace(cfg.Region) == "" {
		cfg.Region = defaultRegion
	}

	creds, err := cfg.credentials(ctx)
	if err != nil {
		return nil, err
	}

	client := s3.New(s3.Options{
		Region:                     cfg.Region,
		BaseEndpoint:               aws.String(cfg.url()),
		UsePathStyle:               !cfg.VirtualHosted,
		Credentials:                creds,
		HTTPClient:                 &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)},
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		RetryMaxAttempts:           3,
	})

	return &Store{client: client, bucket: cfg.Bucket, region: cfg.Region}, nil
}

func missing(err error) bool {
	if apiErr, ok := errors.AsType[smithy.APIError](err); ok {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound", "NoSuchBucket":
			return true
		}
	}

	return false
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

		_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(s.bucket)})
		if err == nil {
			return nil
		}

		if missing(err) {
			_, err = s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(s.bucket)})

			apiErr, isAPI := errors.AsType[smithy.APIError](err)
			if err == nil || (isAPI && apiErr.ErrorCode() == "BucketAlreadyOwnedByYou") {
				return nil
			}
		}

		lastErr = err
	}

	return fmt.Errorf("ensure bucket %s: %w", s.bucket, lastErr)
}

func (s *Store) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          r,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	}, s3.WithAPIOptions(v4.SwapComputePayloadSHA256ForUnsignedPayloadMiddleware))
	if err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}

	return nil
}

func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, Object, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if missing(err) {
		return nil, Object{}, ErrNotFound
	}

	if err != nil {
		return nil, Object{}, fmt.Errorf("get object %s: %w", key, err)
	}

	return out.Body, Object{Size: aws.ToInt64(out.ContentLength), ContentType: aws.ToString(out.ContentType)}, nil
}

func (s *Store) Copy(ctx context.Context, src, dst string) error {
	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(s.bucket),
		Key:        aws.String(dst),
		CopySource: aws.String(escapeKey(s.bucket + "/" + src)),
	})
	if missing(err) {
		return ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("copy object %s to %s: %w", src, dst, err)
	}

	return nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	input := &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)}
	if _, err := s.client.DeleteObject(ctx, input); err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}

	return nil
}

func escapeKey(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}

	return strings.Join(parts, "/")
}
