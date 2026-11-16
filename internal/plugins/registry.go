package plugins

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/plugins/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/plugins/adapter/out/postgres"
	dbgen "github.com/aretedu/mneme-cards/internal/plugins/adapter/out/postgres/sqlc"
	"github.com/aretedu/mneme-cards/internal/plugins/builtin"
	"github.com/aretedu/mneme-cards/internal/plugins/domain"
)

var ErrUnknown = rest.ErrUnknown

type Store interface {
	Choices(ctx context.Context, userID uuid.UUID) (map[string]bool, error)
	Set(ctx context.Context, userID uuid.UUID, pluginID string, installed bool, at time.Time) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type Listed struct {
	Manifest  domain.Manifest
	Installed bool
}

type Module struct {
	ordered []domain.Manifest
	byKey   map[string]domain.Manifest
	latest  map[string]int
	store   Store
	rest    *rest.Handler
}

var _ content.Plugins = (*Module)(nil)

func New(db dbgen.DBTX) (*Module, error) {
	return NewWith(builtin.Manifests(), postgres.NewRepository(db))
}

func NewWith(manifests []domain.Manifest, store Store) (*Module, error) {
	m := &Module{byKey: map[string]domain.Manifest{}, latest: map[string]int{}, store: store}
	for _, manifest := range manifests {
		if err := manifest.Validate(); err != nil {
			return nil, err
		}
		key := keyOf(manifest.ID, manifest.Version)
		if _, dup := m.byKey[key]; dup {
			return nil, fmt.Errorf("plugin %s is registered twice", key)
		}
		m.byKey[key] = manifest
		m.latest[manifest.ID] = max(m.latest[manifest.ID], manifest.Version)
		m.ordered = append(m.ordered, manifest)
	}
	m.rest = rest.NewHandler(m)
	return m, nil
}

func (m *Module) Routes(mux *http.ServeMux) {
	m.rest.Routes(mux)
}

func (m *Module) List() []domain.Manifest {
	out := make([]domain.Manifest, 0, len(m.latest))
	for _, manifest := range m.ordered {
		if m.latest[manifest.ID] == manifest.Version {
			out = append(out, manifest)
		}
	}
	slices.SortStableFunc(out, func(a, b domain.Manifest) int {
		if a.Builtin != b.Builtin {
			if a.Builtin {
				return -1
			}
			return 1
		}
		return 0
	})
	return out
}

func (m *Module) Listing(ctx context.Context, userID uuid.UUID, query string) ([]Listed, error) {
	choices := map[string]bool{}
	if m.store != nil {
		var err error
		if choices, err = m.store.Choices(ctx, userID); err != nil {
			return nil, err
		}
	}
	query = strings.ToLower(strings.TrimSpace(query))
	var out []Listed
	for _, manifest := range m.List() {
		if query != "" && !strings.Contains(strings.ToLower(manifest.Name+" "+manifest.Description+" "+manifest.ID+" "+manifest.Author), query) {
			continue
		}
		installed, chosen := choices[manifest.ID]
		if !chosen {
			installed = manifest.Builtin
		}
		out = append(out, Listed{Manifest: manifest, Installed: installed})
	}
	return out, nil
}

func (m *Module) SetInstalled(ctx context.Context, userID uuid.UUID, pluginID string, installed bool) error {
	if _, ok := m.latest[pluginID]; !ok {
		return ErrUnknown
	}
	if m.store == nil {
		return errors.New("plugin installs are not stored")
	}
	return m.store.Set(ctx, userID, pluginID, installed, time.Now().UTC())
}

func (m *Module) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if m.store == nil {
		return nil
	}
	return m.store.DeleteUser(ctx, userID)
}

func (m *Module) Check(plugin string, version int, placement content.Placement, params content.Params) (content.Params, error) {
	manifest, ok := m.byKey[keyOf(plugin, version)]
	if !ok {
		return nil, fmt.Errorf("plugin %s v%d is not available", plugin, version)
	}
	if !manifest.Allows(placement) {
		return nil, fmt.Errorf("plugin %s cannot be used %s", plugin, placementName(placement))
	}
	return manifest.CheckParams(params)
}

func (m *Module) Plain(plugin string, params content.Params) string {
	if manifest, ok := m.find(plugin); ok && manifest.Hooks.Plain != nil {
		return manifest.Hooks.Plain(params)
	}
	return ""
}

func (m *Module) Spoken(plugin string, params content.Params) string {
	if manifest, ok := m.find(plugin); ok && manifest.Hooks.Spoken != nil {
		return manifest.Hooks.Spoken(params)
	}
	return ""
}

func (m *Module) Voice(plugin string, params content.Params) string {
	if manifest, ok := m.find(plugin); ok && manifest.Hooks.Voice != nil {
		return manifest.Hooks.Voice(params)
	}
	return ""
}

func (m *Module) find(plugin string) (domain.Manifest, bool) {
	manifest, ok := m.byKey[keyOf(plugin, m.latest[plugin])]
	return manifest, ok
}

func keyOf(id string, version int) string {
	return fmt.Sprintf("%s@%d", id, version)
}

func placementName(p content.Placement) string {
	if p == content.Inline {
		return "inside a paragraph"
	}
	return "as a block"
}

func (m *Module) Rows(ctx context.Context, userID uuid.UUID, query string) ([]rest.Listed, error) {
	listed, err := m.Listing(ctx, userID, query)
	if err != nil {
		return nil, err
	}
	out := make([]rest.Listed, 0, len(listed))
	for _, l := range listed {
		out = append(out, rest.Listed{Manifest: l.Manifest, Installed: l.Installed})
	}
	return out, nil
}
