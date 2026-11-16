package plugins

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/aretedu/mneme-cards/internal/content"
	"github.com/aretedu/mneme-cards/internal/plugins/adapter/in/rest"
	"github.com/aretedu/mneme-cards/internal/plugins/builtin"
	"github.com/aretedu/mneme-cards/internal/plugins/domain"
)

type Module struct {
	ordered []domain.Manifest
	byKey   map[string]domain.Manifest
	latest  map[string]int
	rest    *rest.Handler
}

var _ content.Plugins = (*Module)(nil)

func New() (*Module, error) {
	return NewWith(builtin.Manifests())
}

func NewWith(manifests []domain.Manifest) (*Module, error) {
	m := &Module{byKey: map[string]domain.Manifest{}, latest: map[string]int{}}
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
	m.rest = rest.NewHandler(m.List)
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
