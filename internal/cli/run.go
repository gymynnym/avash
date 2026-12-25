package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"strings"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
	"github.com/gymynnym/avash/internal/event"
	"github.com/gymynnym/avash/internal/gravatar"
)

const (
	DefaultConfigFile = "avash.toml"
	DefaultAvatarDir  = "./avatars"

	EnvGravatarAccessToken = "GRAVATAR_ACCESS_TOKEN"
	EnvGravatarEmail       = "GRAVATAR_EMAIL"
)

func runCommand(ctx context.Context, args []string, opts Options) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(opts.Stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(opts.Stderr, `Usage: avash run [options]

Options:
  -c, --config-file <path>   Path to the TOML configuration file (default %q)
  -d, --avatar-dir <dir>     Path to the avatar image directory (default %q)
      --dry-run              Evaluate events without modifying Gravatar
  -h, --help                 Show this help message
`, DefaultConfigFile, DefaultAvatarDir)
	}

	configFile := DefaultConfigFile
	avatarDir := DefaultAvatarDir
	dryRun := false

	fs.StringVar(&configFile, "c", DefaultConfigFile, "")
	fs.StringVar(&configFile, "config-file", DefaultConfigFile, "")
	fs.StringVar(&avatarDir, "d", DefaultAvatarDir, "")
	fs.StringVar(&avatarDir, "avatar-dir", DefaultAvatarDir, "")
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

	accessToken, emailHash, err := validateRunEnv(opts.Getenv)
	if err != nil {
		return err
	}

	cfg, err := config.Load(configFile)
	if err != nil {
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
	if !matched {
		if cfg.DefaultAvatar == "" {
			_, err = fmt.Fprintln(opts.Stdout, "No matching event found; avatar unchanged.")
			return err
		}
		defaultPath, err := resolveDefaultAvatarPath(cfg.DefaultAvatar, avatarDir)
		if err != nil {
			return err
		}
		if dryRun {
			_, err = fmt.Fprintf(opts.Stdout, "No matching event found; falling back to default avatar (%s); dry run skipped Gravatar update.\n", defaultPath)
			return err
		}
		img, err := avatar.Load(defaultPath, "default", "default")
		if err != nil {
			return err
		}
		svc := gravatar.NewService(opts.GravatarAPI)
		result, err := svc.Sync(ctx, accessToken, emailHash, img)
		if err != nil {
			return err
		}
		switch result.Status {
		case gravatar.StatusUnchanged:
			_, err = fmt.Fprintf(opts.Stdout, "No matching event found; default avatar (%s) is already active (image_id=%s), unchanged.\n", defaultPath, result.ImageID)
		case gravatar.StatusSelected:
			_, err = fmt.Fprintf(opts.Stdout, "No matching event found; switched to existing default avatar (%s, image_id=%s).\n", defaultPath, result.ImageID)
		case gravatar.StatusUploaded:
			_, err = fmt.Fprintf(opts.Stdout, "No matching event found; uploaded and activated default avatar (%s, image_id=%s).\n", defaultPath, result.ImageID)
		}
		return err
	}

	if dryRun {
		_, err = fmt.Fprintf(opts.Stdout, "Matched event %s/%s (%s); dry run skipped Gravatar update.\n", match.Event, match.Key, match.ImagePath)
		return err
	}

	img, err := avatar.Load(match.ImagePath, match.Event, match.Key)
	if err != nil {
		return err
	}

	svc := gravatar.NewService(opts.GravatarAPI)
	result, err := svc.Sync(ctx, accessToken, emailHash, img)
	if err != nil {
		return err
	}

	switch result.Status {
	case gravatar.StatusUnchanged:
		_, err = fmt.Fprintf(opts.Stdout, "Matched event %s/%s (%s); avatar is already active (image_id=%s), unchanged.\n", match.Event, match.Key, match.ImagePath, result.ImageID)
	case gravatar.StatusSelected:
		_, err = fmt.Fprintf(opts.Stdout, "Matched event %s/%s (%s); switched to existing avatar (image_id=%s).\n", match.Event, match.Key, match.ImagePath, result.ImageID)
	case gravatar.StatusUploaded:
		_, err = fmt.Fprintf(opts.Stdout, "Matched event %s/%s (%s); uploaded and activated new avatar (image_id=%s).\n", match.Event, match.Key, match.ImagePath, result.ImageID)
	}
	return err
}

func validateRunEnv(getenv func(string) string) (string, string, error) {
	var errs []error
	accessToken := strings.TrimSpace(getenv(EnvGravatarAccessToken))
	if accessToken == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s (obtain a token with 'avash auth')", EnvGravatarAccessToken))
	}

	email := strings.TrimSpace(getenv(EnvGravatarEmail))
	var emailHash string
	if email == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s (your Gravatar account email address)", EnvGravatarEmail))
	} else {
		parsed, err := mail.ParseAddress(email)
		if err != nil || parsed.Address != email {
			errs = append(errs, fmt.Errorf("invalid %s: expected a valid email address", EnvGravatarEmail))
		} else {
			emailHash = hashEmail(email)
		}
	}

	if len(errs) > 0 {
		return "", "", errors.Join(errs...)
	}
	return accessToken, emailHash, nil
}

func hashEmail(email string) string {
	normalized := strings.ToLower(strings.TrimSpace(email))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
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
