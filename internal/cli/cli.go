package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	blueskyapi "github.com/gymynnym/avash/internal/api/bluesky"
	discordapi "github.com/gymynnym/avash/internal/api/discord"
	gravatarapi "github.com/gymynnym/avash/internal/api/gravatar"
	holidayapi "github.com/gymynnym/avash/internal/api/holiday"
	"github.com/gymynnym/avash/internal/api/openmeteo"
	slackapi "github.com/gymynnym/avash/internal/api/slack"
	"github.com/gymynnym/avash/internal/event"
	"github.com/gymynnym/avash/internal/gravatar"
	"github.com/gymynnym/avash/internal/provider"
)

type OAuthAPI interface {
	AuthorizeURL(clientID, redirectURI, state string) string
	ExchangeCode(ctx context.Context, clientID, clientSecret, redirectURI, code string) (*gravatarapi.TokenResponse, error)
}

type Options struct {
	Version         string
	Stdin           io.Reader
	Stdout          io.Writer
	Stderr          io.Writer
	Getenv          func(string) string
	Now             func() time.Time
	GravatarAPI     gravatar.API
	BlueskyAPI      provider.BlueskyAPI
	SlackAPI        provider.SlackAPI
	DiscordAPI      provider.DiscordAPI
	Providers       []provider.Provider
	OAuthAPI        OAuthAPI
	WeatherProvider event.WeatherProvider
	HolidayProvider event.HolidayProvider
}

func DefaultOptions(version string) Options {
	gravatarClient := gravatarapi.NewClient()
	return Options{
		Version:         version,
		Stdin:           os.Stdin,
		Stdout:          os.Stdout,
		Stderr:          os.Stderr,
		Getenv:          os.Getenv,
		Now:             time.Now,
		GravatarAPI:     gravatarClient,
		BlueskyAPI:      blueskyapi.NewClient(),
		SlackAPI:        slackapi.NewClient(),
		DiscordAPI:      discordapi.NewClient(version),
		OAuthAPI:        gravatarClient,
		WeatherProvider: openmeteo.NewClient(),
		HolidayProvider: holidayapi.NewClient(),
	}
}

func Execute(ctx context.Context, args []string, opts Options) error {
	opts = normalizeOptions(opts)
	if len(args) == 0 {
		printUsage(opts.Stdout)
		return nil
	}

	switch args[0] {
	case "run":
		return runCommand(ctx, args[1:], opts)
	case "set":
		return setCommand(ctx, args[1:], opts)
	case "generate":
		return generateCommand(args[1:], opts)
	case "auth":
		return authCommand(ctx, args[1:], opts)
	case "version", "-v", "--version":
		_, err := fmt.Fprintf(opts.Stdout, "avash %s\n", opts.Version)
		return err
	case "help", "-h", "--help":
		printUsage(opts.Stdout)
		return nil
	default:
		printUsage(opts.Stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func normalizeOptions(opts Options) Options {
	if opts.Version == "" {
		opts.Version = "dev"
	}
	if opts.Stdin == nil {
		opts.Stdin = os.Stdin
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	if opts.Getenv == nil {
		opts.Getenv = os.Getenv
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.GravatarAPI == nil || opts.OAuthAPI == nil {
		client := gravatarapi.NewClient()
		if opts.GravatarAPI == nil {
			opts.GravatarAPI = client
		}
		if opts.OAuthAPI == nil {
			opts.OAuthAPI = client
		}
	}
	if opts.BlueskyAPI == nil {
		opts.BlueskyAPI = blueskyapi.NewClient()
	}
	if opts.SlackAPI == nil {
		opts.SlackAPI = slackapi.NewClient()
	}
	if opts.DiscordAPI == nil {
		opts.DiscordAPI = discordapi.NewClient(opts.Version)
	}
	if opts.WeatherProvider == nil {
		opts.WeatherProvider = openmeteo.NewClient()
	}
	if opts.HolidayProvider == nil {
		opts.HolidayProvider = holidayapi.NewClient()
	}
	return opts
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprint(w, `Usage: avash <command> [options]

Commands:
  run       Evaluate configured events and update target provider avatars
  set       Update target provider avatars directly to a specified image
  generate  Composite event avatars from a base avatar and transparent overlays
  auth      Run the one-time Gravatar OAuth2 flow to obtain an access token
  version   Print the avash version
  help      Show this help message
`)
}
