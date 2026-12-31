package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/gymynnym/avash/internal/config"
	"github.com/gymynnym/avash/internal/provider"
)

type targetListFlag struct {
	specified bool
	values    []string
}

func (f *targetListFlag) String() string {
	return strings.Join(f.values, ",")
}

func (f *targetListFlag) Set(raw string) error {
	f.specified = true
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	for part := range strings.SplitSeq(trimmed, ",") {
		name := strings.ToLower(strings.TrimSpace(part))
		if name == "" {
			continue
		}
		f.values = append(f.values, name)
	}
	return nil
}

func buildProviderRegistry(opts Options) *provider.Registry {
	if len(opts.Providers) > 0 {
		return provider.NewRegistry(opts.Providers...)
	}
	return provider.NewRegistry(
		provider.NewGravatarProvider(opts.GravatarAPI),
		provider.NewBlueskyProvider(opts.BlueskyAPI),
		provider.NewSlackProvider(opts.SlackAPI),
		provider.NewDiscordProvider(opts.DiscordAPI),
	)
}

func resolveTargets(opts Options, cfg *config.Config, flagTargets targetListFlag) ([]provider.Provider, error) {
	registry := buildProviderRegistry(opts)
	if flagTargets.specified {
		return registry.Resolve(flagTargets.values, true, opts.Getenv)
	}
	if cfg != nil && cfg.HasTargets() {
		return registry.Resolve(cfg.Targets, true, opts.Getenv)
	}
	return registry.Resolve(nil, false, opts.Getenv)
}

func targetNames(providers []provider.Provider) string {
	names := make([]string, len(providers))
	for i, p := range providers {
		names[i] = p.Name()
	}
	return strings.Join(names, ", ")
}

func writeSyncResults(w io.Writer, prefix string, results []provider.SyncResult) error {
	for _, res := range results {
		var err error
		switch res.Status {
		case provider.StatusUnchanged:
			_, err = fmt.Fprintf(w, "%s [%s]: avatar is already active (image_id=%s), unchanged.\n", prefix, res.Provider, res.ImageID)
		case provider.StatusSelected:
			_, err = fmt.Fprintf(w, "%s [%s]: switched to existing avatar (image_id=%s).\n", prefix, res.Provider, res.ImageID)
		case provider.StatusUploaded:
			_, err = fmt.Fprintf(w, "%s [%s]: uploaded and activated new avatar (image_id=%s).\n", prefix, res.Provider, res.ImageID)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
