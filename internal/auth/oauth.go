package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var scopes = []string{
	"https://www.googleapis.com/auth/script.projects",
	"https://www.googleapis.com/auth/script.deployments",
	"https://www.googleapis.com/auth/documents",
	"https://www.googleapis.com/auth/drive.readonly",
	"https://www.googleapis.com/auth/script.external_request",
}

// GetClient returns an authenticated HTTP client for the Google APIs.
// It loads a cached token from tokenPath or runs the OAuth2 flow if the
// cached token is missing or cannot be refreshed.
func GetClient(credJSON []byte, tokenPath string, logf func(string, ...any)) (*http.Client, error) {
	config, err := google.ConfigFromJSON(credJSON, scopes...)
	if err != nil {
		return nil, fmt.Errorf("parse credentials: %w", err)
	}

	tok, err := loadToken(tokenPath)
	if err == nil {
		logf("loaded cached token (expires %s)", tok.Expiry.Format(time.RFC3339))
		src := config.TokenSource(context.Background(), tok)
		newTok, err := src.Token()
		if err == nil {
			if newTok.AccessToken != tok.AccessToken {
				logf("token was refreshed")
				_ = saveToken(tokenPath, newTok)
			}
			return config.Client(context.Background(), newTok), nil
		}
		logf("cached token unusable, re-authenticating: %v", err)
		_ = os.Remove(tokenPath)
	}

	tok, err = runOAuthFlow(config, logf)
	if err != nil {
		return nil, err
	}
	if err := saveToken(tokenPath, tok); err != nil {
		logf("warning: could not cache token: %v", err)
	}
	return config.Client(context.Background(), tok), nil
}

// runOAuthFlow performs the OAuth2 authorization code flow.
// It tries a localhost redirect first, falling back to manual code entry.
func runOAuthFlow(config *oauth2.Config, logf func(string, ...any)) (*oauth2.Token, error) {
	tok, err := localServerFlow(config, logf)
	if err != nil {
		logf("localhost redirect unavailable (%v), falling back to manual flow", err)
		return manualFlow(config, logf)
	}
	return tok, nil
}

func localServerFlow(config *oauth2.Config, logf func(string, ...any)) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	config.RedirectURL = fmt.Sprintf("http://127.0.0.1:%d/callback", port)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if errMsg := r.URL.Query().Get("error"); errMsg != "" {
			errCh <- fmt.Errorf("oauth error: %s", errMsg)
			fmt.Fprintln(w, "Authorization failed. You may close this window.")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no code in callback")
			fmt.Fprintln(w, "Authorization failed. You may close this window.")
			return
		}
		codeCh <- code
		fmt.Fprintln(w, "Authorization successful! You may close this window.")
	})

	server := &http.Server{Handler: mux}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()

	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	fmt.Fprintf(os.Stderr, "Opening browser for authorization...\n")

	if err := openBrowser(authURL); err != nil {
		return nil, fmt.Errorf("open browser: %w", err)
	}

	logf("waiting for OAuth callback on port %d", port)

	select {
	case code := <-codeCh:
		return config.Exchange(context.Background(), code)
	case err := <-errCh:
		return nil, err
	case <-time.After(5 * time.Minute):
		return nil, fmt.Errorf("timed out waiting for authorization")
	}
}

func manualFlow(config *oauth2.Config, logf func(string, ...any)) (*oauth2.Token, error) {
	config.RedirectURL = "urn:ietf:wg:oauth:2.0:oob"
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.ApprovalForce)

	fmt.Fprintf(os.Stderr, "Go to the following link in your browser:\n\n  %s\n\n", authURL)
	fmt.Fprintf(os.Stderr, "Enter authorization code: ")

	code, err := readFromTTY()
	if err != nil {
		return nil, fmt.Errorf("read auth code: %w", err)
	}

	return config.Exchange(context.Background(), code)
}

// readFromTTY reads a line from /dev/tty so it works even when stdin is piped.
func readFromTTY() (string, error) {
	tty, err := os.Open("/dev/tty")
	if err != nil {
		// Fallback to stdin if /dev/tty is not available.
		var code string
		if _, err := fmt.Scan(&code); err != nil {
			return "", err
		}
		return code, nil
	}
	defer tty.Close()

	var code string
	if _, err := fmt.Fscan(tty, &code); err != nil {
		return "", err
	}
	return code, nil
}

func loadToken(path string) (*oauth2.Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func saveToken(path string, token *oauth2.Token) error {
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "linux":
		return exec.Command("xdg-open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		return fmt.Errorf("unsupported platform %s", runtime.GOOS)
	}
}
