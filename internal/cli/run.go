package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
	"github.com/gymynnym/avash/internal/event"
	"github.com/gymynnym/avash/internal/provider"
)

const (
	DefaultConfigFile = "avash.toml"
	DefaultAvatarDir  = "./avatars"

	EnvGravatarAccessToken = provider.EnvGravatarAccessToken
	EnvGravatarEmail       = provider.EnvGravatarEmail
)

func runCommand(ctx context.Context, args []string, opts Options) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(opts.Stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(opts.Stderr, `Usage: avash run [options]

Options:
  -c, --config-file <path>   Path to the TOML configuration file (default %q)
  -d, --avatar-dir <dir>     Path to the avatar image directory (default %q)
  -t, --target <list>        Comma-separated target providers (overrides avash.toml)
      --dry-run              Evaluate events without updating target providers
  -h, --help                 Show this help message
`, DefaultConfigFile, DefaultAvatarDir)
	}

	configFile := DefaultConfigFile
	avatarDir := DefaultAvatarDir
	var flagTargets targetListFlag
	dryRun := false

	fs.StringVar(&configFile, "c", DefaultConfigFile, "")
	fs.StringVar(&configFile, "config-file", DefaultConfigFile, "")
	fs.StringVar(&avatarDir, "d", DefaultAvatarDir, "")
	fs.StringVar(&avatarDir, "avatar-dir", DefaultAvatarDir, "")
	fs.Var(&flagTargets, "t", "")
	fs.Var(&flagTargets, "target", "")
	fs.BoolVar(&dryRun, "dry-run", false, "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}

	cfg, err := config.Load(configFile)
	if err != nil {
		return err
	}

	targets, err := resolveTargets(opts, cfg, flagTargets)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		_, err = fmt.Fprintln(opts.Stdout, "No targets configured; nothing to update.")
		return err
	}

	if err := provider.ValidateAllEnv(targets, opts.Getenv); err != nil {
		return err
	}

	events, err := event.BuildEvents(cfg, event.Dependencies{
		Weather: opts.WeatherProvider,
		Holiday: opts.HolidayProvider,
	})
	if err != nil {
		return err
	}

	engine := event.NewEngine(events)
	match, matched, err := engine.Evaluate(ctx, opts.Now(), avatarDir)
	if err != nil {
		return err
	}

	var (
		imgPath   string
		eventName string
		key       string
		prefix    string
	)
	if matched {
		imgPath = match.ImagePath
		eventName = match.Event
		key = match.Key
		prefix = fmt.Sprintf("Matched event %s/%s (%s)", match.Event, match.Key, match.ImagePath)
	} else {
		if cfg.DefaultAvatar == "" {
			_, err = fmt.Fprintln(opts.Stdout, "No matching event found; avatar unchanged.")
			return err
		}
		defaultPath, err := resolveDefaultAvatarPath(cfg.DefaultAvatar, avatarDir)
		if err != nil {
			return err
		}
		imgPath = defaultPath
		eventName = "default"
		key = "default"
		prefix = fmt.Sprintf("No matching event found; falling back to default avatar (%s)", defaultPath)
	}

	if dryRun {
		_, err = fmt.Fprintf(opts.Stdout, "%s; targets=[%s]; dry run skipped provider updates.\n", prefix, targetNames(targets))
		return err
	}

	img, err := avatar.Load(imgPath, eventName, key)
	if err != nil {
		return err
	}

	results, syncErr := provider.SyncAll(ctx, targets, opts.Getenv, img)
	if err := writeSyncResults(opts.Stdout, prefix, results); err != nil {
		return err
	}
	return syncErr
}

func resolveDefaultAvatarPath(configured, avatarDir string) (string, error) {
	candidates := []string{configured}
	if !filepath.IsAbs(configured) && avatarDir != "" {
		candidates = append(candidates, filepath.Join(avatarDir, configured))
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("failed to inspect default_avatar %q: %w", candidate, err)
		}
		if info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("default_avatar %q not found", configured)
}
