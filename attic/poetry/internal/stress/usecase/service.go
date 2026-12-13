package usecase

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/aretedu/mneme-poetry/internal/stress/domain"
)

const (
	lookupChunk = 1000
	loadBatch   = 20000
)

type Service struct {
	repo Repository
	now  Clock
}

func NewService(repo Repository, now Clock) *Service {
	return &Service{repo: repo, now: now}
}

type Status struct {
	Ready    bool
	Words    int
	LoadedAt time.Time
}

func (s *Service) Status(ctx context.Context) (Status, error) {
	dict, ok, err := s.repo.Dictionary(ctx)
	if err != nil {
		return Status{}, err
	}

	if !ok {
		return Status{}, nil
	}

	return Status{Ready: dict.Words > 0, Words: dict.Words, LoadedAt: dict.LoadedAt}, nil
}

func (s *Service) Lookup(ctx context.Context, words []string) (map[string][][]int, error) {
	out := make(map[string][][]int, len(words))
	for start := 0; start < len(words); start += lookupChunk {
		chunk := words[start:min(start+lookupChunk, len(words))]

		found, err := s.repo.Lookup(ctx, chunk)
		if err != nil {
			return nil, err
		}

		for word, raw := range found {
			if variants := domain.DecodeVariants(raw); len(variants) > 0 {
				out[word] = variants
			}
		}
	}

	return out, nil
}

func (s *Service) Analyze(ctx context.Context, language, text string) (domain.Analysis, error) {
	if language != "uk" {
		return domain.Analysis{Text: text}, nil
	}

	variants, err := s.Lookup(ctx, domain.WordsToLookup(text))
	if err != nil {
		return domain.Analysis{}, err
	}

	return domain.Analyze(text, variants), nil
}

func (s *Service) Apply(ctx context.Context, language, text string) (string, error) {
	analysis, err := s.Analyze(ctx, language, text)
	if err != nil {
		return "", err
	}

	return analysis.Text, nil
}

func (s *Service) Load(ctx context.Context, path string) error {
	if strings.TrimSpace(path) == "" {
		slog.WarnContext(ctx, "stress dictionary path is not set, automatic stress is limited to marks typed by users")
		return nil
	}

	digest, err := fileDigest(path)
	if err != nil {
		return err
	}

	current, ok, err := s.repo.Dictionary(ctx)
	if err != nil {
		return err
	}

	if ok && current.Digest == digest {
		slog.InfoContext(ctx, "stress dictionary is up to date", "words", current.Words)
		return nil
	}

	started := s.now()
	slog.InfoContext(ctx, "loading stress dictionary", "path", path, "digest", digest)

	file, reader, err := open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	next := func() ([]domain.Entry, error) {
		batch := make([]domain.Entry, 0, loadBatch)
		for len(batch) < loadBatch && scanner.Scan() {
			if entry, ok := domain.ParseEntry(scanner.Text()); ok {
				batch = append(batch, entry)
			}
		}

		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("read stress dictionary: %w", err)
		}

		return batch, nil
	}

	words, err := s.repo.Replace(ctx, digest, s.now(), next)
	if errors.Is(err, domain.ErrLoading) {
		slog.InfoContext(ctx, "another instance is loading the stress dictionary")
		return nil
	}

	if err != nil {
		return err
	}

	slog.InfoContext(ctx, "stress dictionary loaded", "words", words, "took", s.now().Sub(started).String())

	return nil
}

func fileDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open stress dictionary: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash stress dictionary: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func open(path string) (io.Closer, io.Reader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open stress dictionary: %w", err)
	}

	if !strings.HasSuffix(path, ".gz") {
		return f, f, nil
	}

	gz, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		return nil, nil, fmt.Errorf("open gzip stress dictionary: %w", err)
	}

	return f, gz, nil
}
