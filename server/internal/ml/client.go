// Package ml talks to the optional Kestrel ML service.
//
// A nil *Client means ML is turned off; every method is safe to call on it.
package ml

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Dimensions is the embedding size the database schema expects (CLIP ViT-B/32).
const Dimensions = 512

// ErrDisabled is returned when no ML service is configured.
var ErrDisabled = errors.New("ML service is not configured")

// States of the ML service, as reported by State.
const (
	StateOff     = "off"     // no ML service is configured
	StateLoading = "loading" // up, but still loading its models
	StateDown    = "down"    // unreachable or failing
	StateOK      = "ok"
)

// Embedding is one vector returned by the ML service.
type Embedding struct {
	Vector []float32 `json:"embedding"`
	Model  string    `json:"model"`
}

// Client calls the ML service over HTTP.
type Client struct {
	base string
	http *http.Client

	mu      sync.Mutex
	checked time.Time
	state   string
}

// New returns a client for base, or nil when base is empty.
func New(base string) *Client {
	if base == "" {
		return nil
	}
	return &Client{base: base, http: &http.Client{Timeout: 2 * time.Minute}}
}

// Enabled reports whether an ML service is configured.
func (c *Client) Enabled() bool { return c != nil }

// Available reports whether the service is up and its models are loaded.
func (c *Client) Available(ctx context.Context) bool {
	return c.State(ctx) == StateOK
}

// State reports whether the service is off, loading its models, down or
// ready. The answer is cached for 30 seconds.
func (c *Client) State(ctx context.Context) string {
	if c == nil {
		return StateOff
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.checked) < 30*time.Second {
		return c.state
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	c.state = StateDown
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/health", nil)
	if err == nil {
		resp, err := c.http.Do(req)
		if err == nil {
			switch resp.StatusCode {
			case http.StatusOK:
				c.state = StateOK
			case http.StatusServiceUnavailable:
				c.state = StateLoading
			}
			resp.Body.Close()
		}
	}
	c.checked = time.Now()
	return c.state
}

// EmbedText returns the CLIP text embedding for a search query.
func (c *Client) EmbedText(ctx context.Context, text string) (Embedding, error) {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return Embedding{}, err
	}
	return c.post(ctx, "/embed/text", "application/json", body)
}

// EmbedImage returns the CLIP image embedding for a JPEG.
func (c *Client) EmbedImage(ctx context.Context, jpeg []byte) (Embedding, error) {
	return c.post(ctx, "/embed/image", "image/jpeg", jpeg)
}

func (c *Client) post(ctx context.Context, path, contentType string, body []byte) (Embedding, error) {
	var e Embedding
	if c == nil {
		return e, ErrDisabled
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(body))
	if err != nil {
		return e, err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := c.http.Do(req)
	if err != nil {
		return e, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return e, fmt.Errorf("ml %s: %s: %s", path, resp.Status, bytes.TrimSpace(msg))
	}
	if err := json.NewDecoder(resp.Body).Decode(&e); err != nil {
		return e, fmt.Errorf("ml %s: decode response: %w", path, err)
	}
	if len(e.Vector) != Dimensions {
		return e, fmt.Errorf("ml %s: model %q returned %d dimensions, Kestrel expects %d",
			path, e.Model, len(e.Vector), Dimensions)
	}
	return e, nil
}

// VectorLiteral formats v in pgvector's text format, e.g. "[0.1,0.2]".
func VectorLiteral(v []float32) string {
	var b strings.Builder
	b.Grow(len(v) * 11)
	b.WriteByte('[')
	for i, f := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(f), 'f', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}
