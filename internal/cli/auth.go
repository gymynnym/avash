package cli

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	EnvGravatarClientID     = "GRAVATAR_CLIENT_ID"
	EnvGravatarClientSecret = "GRAVATAR_CLIENT_SECRET"
	EnvGravatarRedirectURI  = "GRAVATAR_REDIRECT_URI"
)

func authCommand(ctx context.Context, args []string, opts Options) error {
	fs := flag.NewFlagSet("auth", flag.ContinueOnError)
	fs.SetOutput(opts.Stderr)

	timeout := 5 * time.Minute
	fs.Usage = func() {
		_, _ = fmt.Fprintf(opts.Stderr, `Usage: avash auth [options]

Options:
      --timeout <duration>   Maximum time to wait for the OAuth2 callback (default %s)
  -h, --help                 Show this help message
`, timeout)
	}
	fs.DurationVar(&timeout, "timeout", timeout, "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}

	clientID, clientSecret, redirectURI, parsedRedirect, err := validateAuthEnv(opts.Getenv)
	if err != nil {
		return err
	}

	state, err := randomHex(16)
	if err != nil {
		return fmt.Errorf("failed to generate OAuth2 state: %w", err)
	}

	authURL := opts.OAuthAPI.AuthorizeURL(clientID, redirectURI, state)

	var code string
	if isLoopbackHost(parsedRedirect.Hostname()) {
		code, err = waitForLoopbackCallback(ctx, parsedRedirect, state, timeout, authURL, opts)
	} else {
		code, err = promptForAuthorizationCode(authURL, opts)
	}
	if err != nil {
		return err
	}

	token, err := opts.OAuthAPI.ExchangeCode(ctx, clientID, clientSecret, redirectURI, code)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(opts.Stdout, "Authentication succeeded.\n%s=%s\n", EnvGravatarAccessToken, token.AccessToken)
	return err
}

func validateAuthEnv(getenv func(string) string) (string, string, string, *url.URL, error) {
	var errs []error
	clientID := strings.TrimSpace(getenv(EnvGravatarClientID))
	if clientID == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s", EnvGravatarClientID))
	}

	clientSecret := strings.TrimSpace(getenv(EnvGravatarClientSecret))
	if clientSecret == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s", EnvGravatarClientSecret))
	}

	redirectURI := strings.TrimSpace(getenv(EnvGravatarRedirectURI))
	var parsed *url.URL
	if redirectURI == "" {
		errs = append(errs, fmt.Errorf("missing required environment variable %s", EnvGravatarRedirectURI))
	} else {
		var err error
		parsed, err = url.Parse(redirectURI)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			errs = append(errs, fmt.Errorf("invalid %s: expected an http or https URL", EnvGravatarRedirectURI))
		}
	}

	if len(errs) > 0 {
		return "", "", "", nil, errors.Join(errs...)
	}
	return clientID, clientSecret, redirectURI, parsed, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func waitForLoopbackCallback(ctx context.Context, redirect *url.URL, expectedState string, timeout time.Duration, authURL string, opts Options) (string, error) {
	listenAddr := redirect.Host
	if redirect.Port() == "" {
		if redirect.Scheme == "https" {
			listenAddr = net.JoinHostPort(redirect.Hostname(), "443")
		} else {
			listenAddr = net.JoinHostPort(redirect.Hostname(), "80")
		}
	}

	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return "", fmt.Errorf("failed to listen on redirect URI address %q: %w", listenAddr, err)
	}
	defer func() { _ = listener.Close() }()

	callbackPath := redirect.Path
	if callbackPath == "" {
		callbackPath = "/"
	}

	type callbackResult struct {
		code string
		err  error
	}
	resultCh := make(chan callbackResult, 1)

	mux := http.NewServeMux()
	mux.Handle(callbackPath, newOAuthCallbackHandler(expectedState, func(code string, err error) {
		select {
		case resultCh <- callbackResult{code: code, err: err}:
		default:
		}
	}))

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = server.Serve(listener)
	}()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	_, _ = fmt.Fprintf(opts.Stdout, "Open this URL in your browser to authorize avash:\n%s\n\nWaiting for callback on %s...\n", authURL, redirect.String())

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	select {
	case res := <-resultCh:
		return res.code, res.err
	case <-waitCtx.Done():
		return "", fmt.Errorf("timed out or canceled while waiting for OAuth2 callback: %w", waitCtx.Err())
	}
}

func newOAuthCallbackHandler(expectedState string, deliver func(code string, err error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if errCode := query.Get("error"); errCode != "" {
			desc := query.Get("error_description")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, "Authorization failed: %s\n", errCode)
			deliver("", fmt.Errorf("authorization rejected by provider: %s (%s)", errCode, desc))
			return
		}
		if query.Get("state") != expectedState {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintln(w, "Invalid OAuth2 state.")
			deliver("", errors.New("OAuth2 state mismatch"))
			return
		}
		code := strings.TrimSpace(query.Get("code"))
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintln(w, "Missing authorization code.")
			deliver("", errors.New("OAuth2 callback missing code parameter"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, "Authorization complete. You may close this tab and return to your terminal.")
		deliver(code, nil)
	})
}

func promptForAuthorizationCode(authURL string, opts Options) (string, error) {
	_, _ = fmt.Fprintf(opts.Stdout, "Open this URL in your browser to authorize avash:\n%s\n\nPaste the authorization code and press Enter: ", authURL)
	reader := bufio.NewReader(opts.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", fmt.Errorf("failed to read authorization code: %w", err)
	}
	code := strings.TrimSpace(line)
	if code == "" {
		return "", errors.New("authorization code must not be empty")
	}
	return code, nil
}

func randomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
