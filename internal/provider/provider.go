package provider

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/gymynnym/avash/internal/avatar"
)

type SyncStatus string

const (
	StatusUnchanged SyncStatus = "unchanged"
	StatusSelected  SyncStatus = "selected"
	StatusUploaded  SyncStatus = "uploaded"
)

type SyncResult struct {
	Provider string
	Status   SyncStatus
	ImageID  string
	Tag      string
}

type Provider interface {
	Name() string
	IsConfigured(getenv func(string) string) bool
	ValidateEnv(getenv func(string) string) error
	Sync(ctx context.Context, getenv func(string) string, img *avatar.Image) (SyncResult, error)
}

type Registry struct {
	order     []string
	providers map[string]Provider
}

func NewRegistry(providers ...Provider) *Registry {
	r := &Registry{
		order:     make([]string, 0, len(providers)),
		providers: make(map[string]Provider, len(providers)),
	}
	for _, p := range providers {
		if p == nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(p.Name()))
		if _, exists := r.providers[name]; !exists {
			r.order = append(r.order, name)
		}
		r.providers[name] = p
	}
	return r
}

func (r *Registry) Names() []string {
	return slices.Clone(r.order)
}

func (r *Registry) Resolve(requested []string, defined bool, getenv func(string) string) ([]Provider, error) {
	if defined {
		if len(requested) == 0 {
			return nil, nil
		}
		selected := make([]Provider, 0, len(requested))
		seen := make(map[string]bool, len(requested))
		var errs []error
		for _, raw := range requested {
			name := strings.ToLower(strings.TrimSpace(raw))
			if name == "" {
				continue
			}
			if seen[name] {
				errs = append(errs, fmt.Errorf("duplicate target %q", name))
				continue
			}
			seen[name] = true
			p, ok := r.providers[name]
			if !ok {
				errs = append(errs, fmt.Errorf("unknown target %q (available: %s)", name, strings.Join(r.order, ", ")))
				continue
			}
			selected = append(selected, p)
		}
		if len(errs) > 0 {
			return nil, errors.Join(errs...)
		}
		return selected, nil
	}

	var configured []Provider
	for _, name := range r.order {
		p := r.providers[name]
		if p.IsConfigured(getenv) {
			configured = append(configured, p)
		}
	}
	if len(configured) == 0 {
		var errs []error
		for _, name := range r.order {
			if err := r.providers[name].ValidateEnv(getenv); err != nil {
				errs = append(errs, err)
			}
		}
		if len(errs) == 0 {
			return nil, fmt.Errorf("no configured targets found (available: %s)", strings.Join(r.order, ", "))
		}
		return nil, errors.Join(errs...)
	}
	return configured, nil
}

func ValidateAllEnv(providers []Provider, getenv func(string) string) error {
	var errs []error
	for _, p := range providers {
		if err := p.ValidateEnv(getenv); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func SyncAll(ctx context.Context, providers []Provider, getenv func(string) string, img *avatar.Image) ([]SyncResult, error) {
	if len(providers) == 0 {
		return nil, nil
	}

	results := make([]SyncResult, len(providers))
	errs := make([]error, len(providers))
	var group sync.WaitGroup
	for i, p := range providers {
		group.Go(func() {
			res, err := p.Sync(ctx, getenv, img)
			if err != nil {
				errs[i] = fmt.Errorf("target %s: %w", p.Name(), err)
				return
			}
			if res.Provider == "" {
				res.Provider = p.Name()
			}
			results[i] = res
		})
	}
	group.Wait()

	completed := make([]SyncResult, 0, len(providers))
	for i, res := range results {
		if errs[i] == nil {
			completed = append(completed, res)
		}
	}
	return completed, errors.Join(errs...)
}
