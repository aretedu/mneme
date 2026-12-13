package postgres

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	dbgen "github.com/aretedu/mneme-audio/internal/speech/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

func (r *Repository) GetChunk(
	ctx context.Context, ownerID uuid.UUID, key string, now time.Time,
) (usecase.Audio, bool, error) {
	row, err := r.queries.TouchChunk(ctx, dbgen.TouchChunkParams{OwnerID: ownerID, Key: key, UsedAt: now})
	if errors.Is(err, pgx.ErrNoRows) {
		return usecase.Audio{}, false, nil
	}

	if err != nil {
		return usecase.Audio{}, false, fmt.Errorf("select chunk: %w", err)
	}

	samples, err := decodeSamples(row.Data, int(row.Samples))
	if err != nil {
		return usecase.Audio{}, false, fmt.Errorf("decode chunk %s: %w", key, err)
	}

	return usecase.Audio{Samples: samples, Rate: int(row.Rate)}, true, nil
}

func (r *Repository) PutChunk(
	ctx context.Context, ownerID uuid.UUID, key string, audio usecase.Audio, now time.Time, budget int64,
) error {
	if len(audio.Samples) == 0 || len(audio.Samples) > math.MaxInt32 {
		return fmt.Errorf("chunk has %d samples", len(audio.Samples))
	}

	data, err := encodeSamples(audio.Samples)
	if err != nil {
		return fmt.Errorf("encode chunk: %w", err)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := r.queries.WithTx(tx)
	if err := q.UpsertChunk(ctx, dbgen.UpsertChunkParams{
		OwnerID:   ownerID,
		Key:       key,
		Rate:      int32(audio.Rate),
		Samples:   int32(len(audio.Samples)),
		Data:      data,
		SizeBytes: int32(len(data)),
		CreatedAt: now,
	}); err != nil {
		return fmt.Errorf("insert chunk: %w", err)
	}

	if _, err := q.EvictChunks(ctx, dbgen.EvictChunksParams{OwnerID: ownerID, Budget: budget}); err != nil {
		return fmt.Errorf("evict chunks: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

func (r *Repository) ExpireChunks(ctx context.Context, before time.Time) (int, error) {
	n, err := r.queries.ExpireChunks(ctx, before)
	if err != nil {
		return 0, fmt.Errorf("expire chunks: %w", err)
	}

	return int(n), nil
}

func encodeSamples(samples []float32) ([]byte, error) {
	pcm := make([]byte, 2*len(samples))
	for i, s := range samples {
		v := math.Round(float64(max(-1, min(1, s))) * math.MaxInt16)
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(int16(v)))
	}

	var buf bytes.Buffer

	w, err := flate.NewWriter(&buf, flate.BestSpeed)
	if err != nil {
		return nil, err
	}

	if _, err := w.Write(pcm); err != nil {
		return nil, err
	}

	if err := w.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func decodeSamples(data []byte, count int) ([]float32, error) {
	pcm := make([]byte, 2*count)

	r := flate.NewReader(bytes.NewReader(data))
	defer r.Close()

	if _, err := io.ReadFull(r, pcm); err != nil {
		return nil, err
	}

	if n, _ := r.Read(make([]byte, 1)); n != 0 {
		return nil, errors.New("chunk holds more samples than recorded")
	}

	out := make([]float32, count)
	for i := range out {
		out[i] = float32(int16(binary.LittleEndian.Uint16(pcm[2*i:]))) / math.MaxInt16
	}

	return out, nil
}
