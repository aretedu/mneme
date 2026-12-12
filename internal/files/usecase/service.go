package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/aretedu/mneme-drive/internal/files/config"
	"github.com/aretedu/mneme-drive/internal/files/domain"
	"github.com/aretedu/mneme-kit/audit"
	"github.com/aretedu/mneme-kit/telemetry"
)

const instrumentation = "github.com/aretedu/mneme-drive/internal/files"

var (
	tracer      = telemetry.Tracer(instrumentation)
	storedBytes = telemetry.Counter(
		instrumentation, "mneme.drive.stored_bytes", "By", "Bytes stored, by service and source",
	)
	freedBytes    = telemetry.Counter(instrumentation, "mneme.drive.freed_bytes", "By", "Bytes freed, by reason")
	quotaRejected = telemetry.Counter(
		instrumentation, "mneme.drive.quota_rejected", "{file}", "Files rejected because the quota was full",
	)
)

type Service struct {
	repo     Repository
	store    Store
	owners   Owners
	plans    Plans
	services map[string]bool
	cfg      config.Config
	clock    Clock
	audit    audit.Recorder
}

var _ Files = (*Service)(nil)

func NewService(
	cfg config.Config, services []string, repo Repository, store Store, owners Owners, plans Plans, clock Clock,
) *Service {
	allowed := make(map[string]bool, len(services))
	for _, s := range services {
		allowed[s] = true
	}

	return &Service{
		repo: repo, store: store, owners: owners, plans: plans, services: allowed, cfg: cfg, clock: clock,
		audit: audit.Discard,
	}
}

func (s *Service) UseAudit(recorder audit.Recorder) {
	s.audit = recorder
}

func (s *Service) recordFile(ctx context.Context, kind string, file domain.File) {
	s.audit.Record(ctx, file.OwnerID, kind, audit.Subject{Type: "file", ID: file.ID.String()}, map[string]any{
		"name": file.Name, "service": file.Service, "bytes": file.Size,
	})
}

func (s *Service) Services() []string {
	return slices.Sorted(maps.Keys(s.services))
}

func (s *Service) now() time.Time {
	return s.clock().UTC().Truncate(time.Microsecond)
}

func (s *Service) Upload(ctx context.Context, header domain.Header, content io.Reader) (_ domain.File, err error) {
	ctx, span := tracer.Start(ctx, "files.Upload")
	defer func() { telemetry.End(span, err) }()

	file, err := domain.NewFile(uuid.NewV7(), header, s.services, s.cfg.MaxFileBytes, s.now())
	if err != nil {
		return domain.File{}, err
	}

	span.SetAttributes(attribute.String("mneme.service", file.Service), attribute.Int64("mneme.bytes", file.Size))

	quota, err := s.precheck(ctx, file)
	if err != nil {
		return domain.File{}, err
	}

	exact := &exactReader{r: content, want: file.Size}
	if err := s.store.Put(ctx, file.ObjectKey, exact, file.Size, file.ContentType); err != nil {
		if exact.err != nil {
			err = exact.err
		}

		return domain.File{}, s.discard(ctx, file, err)
	}

	if err := exact.finish(); err != nil {
		return domain.File{}, s.discard(ctx, file, err)
	}

	if err := s.save(ctx, file, quota); err != nil {
		return domain.File{}, s.discard(ctx, file, err)
	}

	storedBytes.Add(ctx, file.Size, metric.WithAttributes(
		attribute.String("mneme.service", file.Service), attribute.String("mneme.source", "upload"),
	))
	slog.InfoContext(ctx, "file stored", "file_id", file.ID.String(), "service", file.Service, "bytes", file.Size)
	s.recordFile(ctx, "file_uploaded", file)

	return file, nil
}

func (s *Service) Copy(
	ctx context.Context, ownerID, fileID, newOwnerID uuid.UUID, name string,
) (_ domain.File, err error) {
	ctx, span := tracer.Start(ctx, "files.Copy")
	defer func() { telemetry.End(span, err) }()

	if newOwnerID == uuid.Nil() {
		return domain.File{}, &domain.ValidationError{Message: "new owner is required"}
	}

	source, err := s.repo.Get(ctx, ownerID, fileID)
	if err != nil {
		return domain.File{}, err
	}

	file := source.Copied(uuid.NewV7(), newOwnerID, name, s.now())

	quota, err := s.precheck(ctx, file)
	if err != nil {
		return domain.File{}, err
	}

	if err := s.store.Copy(ctx, source.ObjectKey, file.ObjectKey); err != nil {
		return domain.File{}, s.discard(ctx, file, fmt.Errorf("copy object: %w", err))
	}

	if err := s.save(ctx, file, quota); err != nil {
		return domain.File{}, s.discard(ctx, file, err)
	}

	storedBytes.Add(ctx, file.Size, metric.WithAttributes(
		attribute.String("mneme.service", file.Service), attribute.String("mneme.source", "copy"),
	))
	s.recordFile(ctx, "file_copied", file)

	return file, nil
}

func (s *Service) Open(ctx context.Context, ownerID, fileID uuid.UUID) (domain.File, io.ReadCloser, error) {
	file, err := s.repo.Get(ctx, ownerID, fileID)
	if err != nil {
		return domain.File{}, nil, err
	}

	body, err := s.store.Get(ctx, file.ObjectKey)
	if err != nil {
		return domain.File{}, nil, fmt.Errorf("open file %s: %w", fileID, err)
	}

	return file, body, nil
}

func (s *Service) Delete(ctx context.Context, ownerID uuid.UUID, fileIDs []uuid.UUID) (Deleted, error) {
	if len(fileIDs) == 0 {
		return Deleted{}, nil
	}

	files, err := s.repo.Delete(ctx, ownerID, fileIDs, s.now())
	if err != nil {
		return Deleted{}, err
	}

	for _, file := range files {
		s.recordFile(ctx, "file_deleted", file)
	}

	return s.drop(ctx, files, "service"), nil
}

func (s *Service) Remove(ctx context.Context, ownerID, fileID uuid.UUID) (_ Deleted, err error) {
	ctx, span := tracer.Start(ctx, "files.Remove")
	defer func() { telemetry.End(span, err) }()

	file, err := s.repo.Get(ctx, ownerID, fileID)
	if err != nil {
		return Deleted{}, err
	}

	if err := s.owners.Release(ctx, file.Service, ownerID, []uuid.UUID{fileID}); err != nil {
		return Deleted{}, fmt.Errorf("release file in %s: %w", file.Service, err)
	}

	files, err := s.repo.Delete(ctx, ownerID, []uuid.UUID{fileID}, s.now())
	if err != nil {
		return Deleted{}, err
	}

	for _, file := range files {
		s.recordFile(ctx, "file_deleted", file)
	}

	return s.drop(ctx, files, "user"), nil
}

func (s *Service) DeleteUserData(ctx context.Context, ownerID uuid.UUID) (Deleted, error) {
	files, err := s.repo.DeleteOwner(ctx, ownerID)
	if err != nil {
		return Deleted{}, err
	}

	if eraser, ok := s.audit.(interface {
		DeleteUser(ctx context.Context, userID uuid.UUID) (int64, error)
	}); ok {
		if _, err := eraser.DeleteUser(ctx, ownerID); err != nil {
			return Deleted{}, err
		}
	}

	deleted := s.drop(ctx, files, "account")
	slog.InfoContext(ctx, "user files deleted",
		"user_id", ownerID.String(), "files", deleted.Files, "bytes", deleted.FreedBytes)

	return deleted, nil
}

func (s *Service) List(ctx context.Context, ownerID uuid.UUID, q ListQuery) ([]domain.File, error) {
	if q.Sort != SortSize {
		q.Sort = SortRecent
	}

	q.Limit = min(max(q.Limit, 1), s.cfg.MaxPageSize+1)
	q.Offset = max(q.Offset, 0)

	return s.repo.List(ctx, ownerID, q)
}

func (s *Service) Usage(ctx context.Context, ownerID uuid.UUID) (domain.Usage, error) {
	return s.repo.Usage(ctx, ownerID, s.planQuota(ctx, ownerID))
}

func (s *Service) planQuota(ctx context.Context, ownerID uuid.UUID) int64 {
	if s.plans == nil {
		return s.cfg.DefaultQuotaBytes
	}

	quota, err := s.plans.QuotaBytes(ctx, ownerID)
	if err != nil || quota <= 0 {
		slog.WarnContext(ctx, "plan quota unavailable, using the default", "owner_id", ownerID, "err", err)
		return s.cfg.DefaultQuotaBytes
	}

	return quota
}

func (s *Service) precheck(ctx context.Context, file domain.File) (int64, error) {
	quota := s.planQuota(ctx, file.OwnerID)

	usage, err := s.repo.Usage(ctx, file.OwnerID, quota)
	if err != nil {
		return 0, err
	}

	if usage.UsedBytes+file.Size > usage.QuotaBytes {
		quotaRejected.Add(ctx, 1)
		return 0, &domain.QuotaError{Used: usage.UsedBytes, Quota: usage.QuotaBytes, Need: file.Size}
	}

	return quota, nil
}

func (s *Service) save(ctx context.Context, file domain.File, quota int64) error {
	err := s.repo.Insert(ctx, file, quota)
	if errors.Is(err, domain.ErrQuotaExceeded) {
		quotaRejected.Add(ctx, 1)
	}

	return err
}

func (s *Service) discard(ctx context.Context, file domain.File, cause error) error {
	if err := s.store.Delete(context.WithoutCancel(ctx), file.ObjectKey); err != nil {
		slog.WarnContext(ctx, "object left behind", "key", file.ObjectKey, "err", err)
	}

	return cause
}

func (s *Service) drop(ctx context.Context, files []domain.File, reason string) Deleted {
	var deleted Deleted

	for _, file := range files {
		if err := s.store.Delete(context.WithoutCancel(ctx), file.ObjectKey); err != nil {
			slog.WarnContext(ctx, "object left behind", "key", file.ObjectKey, "err", err)
		}

		deleted.Files++
		deleted.FreedBytes += file.Size
	}

	if deleted.FreedBytes > 0 {
		freedBytes.Add(ctx, deleted.FreedBytes, metric.WithAttributes(attribute.String("mneme.reason", reason)))
	}

	return deleted
}

var errSizeMismatch = &domain.ValidationError{Message: "content does not match the declared size"}

type exactReader struct {
	r    io.Reader
	want int64
	read int64
	err  error
}

func (e *exactReader) Read(p []byte) (int, error) {
	if remaining := e.want - e.read; int64(len(p)) > remaining {
		p = p[:remaining]
	}

	if len(p) == 0 {
		return 0, io.EOF
	}

	n, err := e.r.Read(p)

	e.read += int64(n)
	if errors.Is(err, io.EOF) && e.read < e.want {
		e.err = errSizeMismatch
		return n, e.err
	}

	if err != nil && !errors.Is(err, io.EOF) {
		e.err = err
	}

	return n, err
}

func (e *exactReader) finish() error {
	if e.read != e.want {
		return errSizeMismatch
	}

	var one [1]byte

	n, err := io.ReadFull(e.r, one[:])
	if n > 0 {
		return errSizeMismatch
	}

	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}

	return nil
}

type Storage struct {
	Usage    domain.Usage
	Override *int64
}

func (s *Service) Storage(ctx context.Context, ownerID uuid.UUID) (Storage, error) {
	usage, err := s.Usage(ctx, ownerID)
	if err != nil {
		return Storage{}, err
	}

	override, err := s.repo.QuotaOverride(ctx, ownerID)
	if err != nil {
		return Storage{}, err
	}

	return Storage{Usage: usage, Override: override}, nil
}

func (s *Service) SetQuotaOverride(ctx context.Context, ownerID uuid.UUID, quota *int64) error {
	if quota != nil && *quota < 0 {
		return &domain.ValidationError{Message: "quota must not be negative"}
	}

	if err := s.repo.SetQuotaOverride(ctx, ownerID, quota, s.now()); err != nil {
		return err
	}

	data := map[string]any{"override": nil}
	if quota != nil {
		data["override"] = *quota
	}

	s.audit.Record(ctx, ownerID, "quota_changed", audit.Subject{Type: "quota", ID: ownerID.String()}, data)
	slog.InfoContext(ctx, "quota override changed", "owner_id", ownerID.String(), "override", data["override"])

	return nil
}
