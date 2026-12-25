package cli

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/gymynnym/avash/internal/config"
	"github.com/gymynnym/avash/internal/generate"
)

const DefaultOverlayDir = "./overlays"

func generateCommand(args []string, opts Options) error {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(opts.Stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(opts.Stderr, `Usage: avash generate [options]

Options:
  -b, --base <path>          Path to the base avatar image (default: generate.base or default_avatar in avash.toml)
  -c, --config-file <path>   Path to the TOML configuration file (default %q)
  -a, --avatar-dir <dir>     Path to the output avatar directory (default %q)
  -o, --overlay-dir <dir>    Path to the transparent overlay directory (default %q)
  -f, --force                Overwrite existing avatar files
      --dry-run              Preview generation targets without writing files
  -h, --help                 Show this help message
`, DefaultConfigFile, DefaultAvatarDir, DefaultOverlayDir)
	}

	configFile := DefaultConfigFile
	basePath := ""
	avatarDir := DefaultAvatarDir
	overlayDir := ""
	force := false
	dryRun := false

	fs.StringVar(&configFile, "c", DefaultConfigFile, "")
	fs.StringVar(&configFile, "config-file", DefaultConfigFile, "")
	fs.StringVar(&basePath, "b", "", "")
	fs.StringVar(&basePath, "base", "", "")
	fs.StringVar(&avatarDir, "a", DefaultAvatarDir, "")
	fs.StringVar(&avatarDir, "d", DefaultAvatarDir, "")
	fs.StringVar(&avatarDir, "avatar-dir", DefaultAvatarDir, "")
	fs.StringVar(&overlayDir, "o", "", "")
	fs.StringVar(&overlayDir, "overlay-dir", "", "")
	fs.BoolVar(&force, "f", false, "")
	fs.BoolVar(&force, "force", false, "")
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

	basePath = strings.TrimSpace(basePath)
	if basePath == "" {
		basePath = cfg.Generate.Base
	}
	if basePath == "" {
		basePath = cfg.DefaultAvatar
	}
	if basePath == "" {
		return errors.New("missing base avatar path: specify -b/--base or set generate.base or default_avatar in avash.toml")
	}

	overlayDir = strings.TrimSpace(overlayDir)
	if overlayDir == "" {
		overlayDir = cfg.Generate.OverlayDir
	}
	if overlayDir == "" {
		overlayDir = DefaultOverlayDir
	}

	results, err := generate.Generate(cfg, generate.Options{
		BasePath:   basePath,
		AvatarDir:  avatarDir,
		OverlayDir: overlayDir,
		Force:      force,
		DryRun:     dryRun,
	})
	if err != nil {
		return err
	}
	if len(results) == 0 {
		_, err = fmt.Fprintln(opts.Stdout, "No active event targets to generate.")
		return err
	}

	var generatedCount, plannedCount, skippedExistsCount, skippedNoOverlayCount int
	for _, item := range results {
		switch item.Status {
		case generate.StatusGenerated:
			generatedCount++
			_, err = fmt.Fprintf(opts.Stdout, "generated %s/%s -> %s (overlay: %s)\n", item.Event, item.Key, item.OutputPath, item.OverlayPath)
		case generate.StatusPlanned:
			plannedCount++
			_, err = fmt.Fprintf(opts.Stdout, "planned   %s/%s -> %s (overlay: %s)\n", item.Event, item.Key, item.OutputPath, item.OverlayPath)
		case generate.StatusSkippedExists:
			skippedExistsCount++
			_, err = fmt.Fprintf(opts.Stdout, "skipped   %s/%s -> %s (already exists)\n", item.Event, item.Key, item.OutputPath)
		case generate.StatusSkippedNoOverlay:
			skippedNoOverlayCount++
			_, err = fmt.Fprintf(opts.Stdout, "skipped   %s/%s (no overlay found)\n", item.Event, item.Key)
		}
		if err != nil {
			return err
		}
	}

	if dryRun {
		_, err = fmt.Fprintf(
			opts.Stdout,
			"Summary (dry run): %d planned, %d skipped (exists), %d skipped (no overlay).\n",
			plannedCount,
			skippedExistsCount,
			skippedNoOverlayCount,
		)
		return err
	}
	_, err = fmt.Fprintf(
		opts.Stdout,
		"Summary: %d generated, %d skipped (exists), %d skipped (no overlay).\n",
		generatedCount,
		skippedExistsCount,
		skippedNoOverlayCount,
	)
	return err
}
