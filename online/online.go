// Package online is the application's side of online activation: it asks the
// seller's licence server (package server) for a licence file.
package online

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrOffline means the licence server could not be reached or did not answer
// like one. Keep the current licence. The cause is wrapped too, such as
// context.Canceled.
var ErrOffline = errors.New("licence server unreachable")

// ServerError is a refusal from the licence server.
type ServerError struct {
	Status  int    // HTTP status
	Code    string // why, such as "machines" (server.Reason); "" from an older server
	Message string // the seller's text for the user; may be ""
}

func (e *ServerError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("licence server refused the request (HTTP %d)", e.Status)
	}
	return e.Message
}

// Client talks to one licence server.
type Client struct {
	URL         string       // such as https://licences.example.com; "" = ErrOffline
	Fingerprint string       // this machine's
	Version     string       // of the application, for the server's log
	HTTP        *http.Client // nil: http.DefaultClient
}

// Activate gets a licence for an activation code and registers this machine.
// The text is not verified yet: pass it to licensing.Manager.Activate.
func (c Client) Activate(ctx context.Context, code string) (string, error) {
	return c.ask(ctx, "/v1/activate", map[string]string{"code": code})
}

// Renew gets the current licence of a machine that is registered already. The
// text is not verified yet: pass it to licensing.Manager.Activate.
func (c Client) Renew(ctx context.Context, licenseID string) (string, error) {
	return c.ask(ctx, "/v1/renew", map[string]string{"license_id": licenseID})
}

func (c Client) ask(ctx context.Context, path string, in map[string]string) (string, error) {
	url := strings.TrimRight(strings.TrimSpace(c.URL), "/")
	if url == "" {
		return "", ErrOffline
	}
	in["fingerprint"], in["version"] = c.Fingerprint, c.Version
	body, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+path, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrOffline, err)
	}
	defer resp.Body.Close()
	var out struct{ License, Error, Code string }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return "", fmt.Errorf("%w: bad answer (HTTP %d): %w", ErrOffline, resp.StatusCode, err)
	}
	if resp.StatusCode == http.StatusOK && out.License != "" {
		return out.License, nil
	}
	if out.Error == "" && out.Code == "" { // JSON, but from a proxy or another site
		return "", fmt.Errorf("%w: bad answer (HTTP %d)", ErrOffline, resp.StatusCode)
	}
	return "", &ServerError{Status: resp.StatusCode, Code: out.Code, Message: out.Error}
}
