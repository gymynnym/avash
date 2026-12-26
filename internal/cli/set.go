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
	"github.com/gymynnym/avash/internal/provider"
)

func setCommand(ctx context.Context, args []string, opts Options) error {
	fs := flag.NewFlagSet("set", flag.ContinueOnError)
	fs.SetOutput(opts.Stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(opts.Stderr, `Usage: avash set [options] <image-path>

Options:
  -c, --config-file <path>   Optional TOML configuration file (default %q if present)
  -t, --target <list>        Comma-separated target providers (overrides avash.toml)
      --dry-run              Validate image and targets without updating providers
  -h, --help                 Show this help message
`, DefaultConfigFile)
	}

	configFile := DefaultConfigFile
	var flagTargets targetListFlag
	dryRun := false

	fs.StringVar(&configFile, "c", DefaultConfigFile, "")
	fs.StringVar(&configFile, "config-file", DefaultConfigFile, "")
	fs.Var(&flagTargets, "t", "")
	fs.Var(&flagTargets, "target", "")
	fs.BoolVar(&dryRun, "dry-run", false, "")

	normalizedArgs := reorderSetArgs(args)
	if err := fs.Parse(normalizedArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if fs.NArg() == 0 {
		fs.Usage()
		return errors.New("missing required avatar image path")
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("expected a single image path, got %d arguments: %s", fs.NArg(), strings.Join(fs.Args(), " "))
	}
	imagePath := strings.TrimSpace(fs.Arg(0))

	configExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "c" || f.Name == "config-file" {
			configExplicit = true
		}
	})

	cfg, err := loadOptionalConfig(configFile, configExplicit)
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

	img, err := avatar.Load(imagePath, "set", setAvatarKey(imagePath))
	if err != nil {
		return err
	}

	prefix := fmt.Sprintf("Set avatar (%s)", imagePath)
	if dryRun {
		_, err = fmt.Fprintf(opts.Stdout, "%s; targets=[%s]; dry run skipped provider updates.\n", prefix, targetNames(targets))
		return err
	}

	results, syncErr := provider.SyncAll(ctx, targets, opts.Getenv, img)
	if err := writeSyncResults(opts.Stdout, prefix, results); err != nil {
		return err
	}
	return syncErr
}

func loadOptionalConfig(path string, explicit bool) (*config.Config, error) {
	if !explicit {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
	}
	return config.Load(path)
}

func setAvatarKey(imagePath string) string {
	base := filepath.Base(imagePath)
	key := strings.TrimSuffix(base, filepath.Ext(base))
	key = strings.TrimSpace(key)
	if key == "" || key == "." {
		return "avatar"
	}
	return key
}

func reorderSetArgs(args []string) []string {
	var flags []string
	var positionals []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if setFlagTakesValue(arg) && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positionals = append(positionals, arg)
	}
	return append(flags, positionals...)
}

func setFlagTakesValue(flagArg string) bool {
	if strings.Contains(flagArg, "=") {
		return false
	}
	switch strings.TrimLeft(flagArg, "-") {
	case "c", "config-file", "t", "target":
		return true
	default:
		return false
	}
}
