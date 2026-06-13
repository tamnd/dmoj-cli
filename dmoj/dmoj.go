// Package dmoj is the library behind the dmoj command: the HTTP client,
// request shaping, and the typed data models for the DMOJ REST API.
//
// DMOJ (Don Mills Online Judge) at https://dmoj.ca/ exposes a public REST API
// at /api/v2/ that requires no key. The Client here paces requests, retries
// transient failures, and decodes every response into typed Go records.
package dmoj

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to DMOJ.
const DefaultUserAgent = "dmoj/dev (+https://github.com/tamnd/dmoj-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://dmoj.ca",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   5,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the DMOJ REST API.
type Client struct {
	http      *http.Client
	baseURL   string
	userAgent string
	rate      time.Duration
	retries   int
	last      time.Time
}

// NewClient returns a Client configured by cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		http:      &http.Client{Timeout: cfg.Timeout},
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		userAgent: cfg.UserAgent,
		rate:      cfg.Rate,
		retries:   cfg.Retries,
	}
}

// get fetches rawURL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// getJSON fetches and JSON-decodes into v.
func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

// ─── wire types ──────────────────────────────────────────────────────────────

type apiResponse struct {
	Data struct {
		Objects json.RawMessage `json:"objects"`
		HasMore bool            `json:"has_more"`
	} `json:"data"`
}

// ─── Problem ─────────────────────────────────────────────────────────────────

// Problem is one record from the DMOJ /api/v2/problems endpoint.
type Problem struct {
	Code    string   `json:"code"`
	Name    string   `json:"name"`
	Types   []string `json:"types"`
	Group   string   `json:"group"`
	Points  float64  `json:"points"`
	Partial bool     `json:"partial"`
	URL     string   `json:"url"`
}

type wireProblem struct {
	Code                  string   `json:"code"`
	Name                  string   `json:"name"`
	Types                 []string `json:"types"`
	Group                 string   `json:"group"`
	Points                float64  `json:"points"`
	Partial               bool     `json:"partial"`
	IsOrganizationPrivate bool     `json:"is_organization_private"`
	IsPublic              bool     `json:"is_public"`
}

func toProblems(wires []wireProblem, base string) []Problem {
	out := make([]Problem, len(wires))
	for i, w := range wires {
		out[i] = Problem{
			Code:    w.Code,
			Name:    w.Name,
			Types:   w.Types,
			Group:   w.Group,
			Points:  w.Points,
			Partial: w.Partial,
			URL:     base + "/problem/" + w.Code,
		}
	}
	return out
}

// Problems returns problems ordered by descending points.
// limit controls how many records come back; 0 means all.
func (c *Client) Problems(ctx context.Context, limit int) ([]Problem, error) {
	params := url.Values{}
	params.Set("ordering", "-points")
	rawURL := c.baseURL + "/api/v2/problems?" + params.Encode()

	var resp apiResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	var wires []wireProblem
	if err := json.Unmarshal(resp.Data.Objects, &wires); err != nil {
		return nil, fmt.Errorf("decode problems: %w", err)
	}
	if limit > 0 && limit < len(wires) {
		wires = wires[:limit]
	}
	return toProblems(wires, c.baseURL), nil
}

// Search returns problems whose name or code matches query.
// limit controls how many records come back; 0 means all.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Problem, error) {
	params := url.Values{}
	params.Set("search", query)
	rawURL := c.baseURL + "/api/v2/problems?" + params.Encode()

	var resp apiResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	var wires []wireProblem
	if err := json.Unmarshal(resp.Data.Objects, &wires); err != nil {
		return nil, fmt.Errorf("decode problems: %w", err)
	}
	if limit > 0 && limit < len(wires) {
		wires = wires[:limit]
	}
	return toProblems(wires, c.baseURL), nil
}

// ─── Contest ─────────────────────────────────────────────────────────────────

// Contest is one record from the DMOJ /api/v2/contests endpoint.
type Contest struct {
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	StartTime string   `json:"start_time"`
	EndTime   string   `json:"end_time"`
	Tags      []string `json:"tags"`
	IsRated   bool     `json:"is_rated"`
	Ongoing   bool     `json:"ongoing"`
	URL       string   `json:"url"`
}

type wireContest struct {
	Key       string   `json:"key"`
	Name      string   `json:"name"`
	StartTime string   `json:"start_time"`
	EndTime   string   `json:"end_time"`
	TimeLimit any      `json:"time_limit"`
	IsRated   bool     `json:"is_rated"`
	RateAll   bool     `json:"rate_all"`
	Tags      []string `json:"tags"`
}

func toContests(wires []wireContest, base string, now time.Time) []Contest {
	out := make([]Contest, len(wires))
	for i, w := range wires {
		ongoing := false
		if start, err := time.Parse(time.RFC3339, w.StartTime); err == nil {
			if end, err := time.Parse(time.RFC3339, w.EndTime); err == nil {
				ongoing = now.After(start) && now.Before(end)
			}
		}
		out[i] = Contest{
			Key:       w.Key,
			Name:      w.Name,
			StartTime: w.StartTime,
			EndTime:   w.EndTime,
			Tags:      w.Tags,
			IsRated:   w.IsRated,
			Ongoing:   ongoing,
			URL:       base + "/contest/" + w.Key,
		}
	}
	return out
}

// Contests returns contests. limit controls how many records come back; 0 means all.
func (c *Client) Contests(ctx context.Context, limit int) ([]Contest, error) {
	rawURL := c.baseURL + "/api/v2/contests"

	var resp apiResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	var wires []wireContest
	if err := json.Unmarshal(resp.Data.Objects, &wires); err != nil {
		return nil, fmt.Errorf("decode contests: %w", err)
	}
	if limit > 0 && limit < len(wires) {
		wires = wires[:limit]
	}
	return toContests(wires, c.baseURL, time.Now()), nil
}

// ─── User ─────────────────────────────────────────────────────────────────────

// User is one record from the DMOJ /api/v2/users endpoint.
type User struct {
	ID                int     `json:"id"`
	Username          string  `json:"username"`
	Points            float64 `json:"points"`
	PerformancePoints float64 `json:"performance_points"`
	ProblemCount      int     `json:"problem_count"`
	Rank              string  `json:"rank"`
	Rating            int     `json:"rating"`
	URL               string  `json:"url"`
}

type wireUser struct {
	ID                int     `json:"id"`
	Username          string  `json:"username"`
	Points            float64 `json:"points"`
	PerformancePoints float64 `json:"performance_points"`
	ProblemCount      int     `json:"problem_count"`
	Rank              string  `json:"rank"`
	Rating            int     `json:"rating"`
}

func toUsers(wires []wireUser, base string) []User {
	out := make([]User, len(wires))
	for i, w := range wires {
		out[i] = User{
			ID:                w.ID,
			Username:          w.Username,
			Points:            w.Points,
			PerformancePoints: w.PerformancePoints,
			ProblemCount:      w.ProblemCount,
			Rank:              w.Rank,
			Rating:            w.Rating,
			URL:               base + "/user/" + w.Username,
		}
	}
	return out
}

// Users returns users. limit controls how many records come back; 0 means all.
func (c *Client) Users(ctx context.Context, limit int) ([]User, error) {
	rawURL := c.baseURL + "/api/v2/users"

	var resp apiResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	var wires []wireUser
	if err := json.Unmarshal(resp.Data.Objects, &wires); err != nil {
		return nil, fmt.Errorf("decode users: %w", err)
	}
	if limit > 0 && limit < len(wires) {
		wires = wires[:limit]
	}
	return toUsers(wires, c.baseURL), nil
}
