// Package gh is Warden's only GitHub client: REST calls on one repo, from a
// closed catalogue pinned by boundary_test.go (Homelab ADR 0011 amendment
// 2026-12-23 (2)). It cannot merge, call GraphQL, change settings or delete.
package gh

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Blacklotus89898/Warden/internal/redact"
)

// Client talks to one repository.
type Client struct {
	Repo    string // owner/name
	Token   string
	BaseURL string // default https://api.github.com
	HTTP    *http.Client
}

var (
	repoRe = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)
	// catalogue: method + path pattern after /repos/<repo>.
	catalogue = []struct {
		method string
		re     *regexp.Regexp
	}{
		{"GET", regexp.MustCompile(`^/git/trees/[A-Za-z0-9._/-]+$`)},
		{"GET", regexp.MustCompile(`^/contents/[A-Za-z0-9._/-]+$`)},
		{"GET", regexp.MustCompile(`^/git/ref/heads/[A-Za-z0-9._/-]+$`)},
		{"POST", regexp.MustCompile(`^/git/refs$`)},
		{"PUT", regexp.MustCompile(`^/contents/[A-Za-z0-9._/-]+$`)},
		{"POST", regexp.MustCompile(`^/pulls$`)},
		{"POST", regexp.MustCompile(`^/issues/[0-9]+/labels$`)},
		{"POST", regexp.MustCompile(`^/issues/[0-9]+/comments$`)},
		{"GET", regexp.MustCompile(`^/pulls/[0-9]+$`)},
	}
)

// Allowed reports whether method+path (no query) is in the catalogue for repo.
func Allowed(method, path, repo string) bool {
	if !repoRe.MatchString(repo) || strings.Contains(repo, "..") {
		return false
	}
	prefix := "/repos/" + repo
	if !strings.HasPrefix(path, prefix+"/") || strings.Contains(path, "..") || strings.Contains(path, "//") || strings.Contains(path, "%") {
		return false
	}
	rest := strings.TrimPrefix(path, prefix)
	for _, c := range catalogue {
		if c.method == method && c.re.MatchString(rest) {
			return true
		}
	}
	return false
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, in, out any) error {
	if !Allowed(method, path, c.Repo) {
		return fmt.Errorf("github: %s %s is outside Warden's catalogue", method, redact.Truncate(path, 120))
	}
	base := c.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	u := base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return fmt.Errorf("github: %s %s: bad request", method, path)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("github: %s %s: unreachable", method, path) // the transport error can echo the URL; keep it out
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &e)
		msg := strings.ReplaceAll(e.Message, c.Token, "[token]")
		if c.Token == "" {
			msg = e.Message
		}
		if (resp.StatusCode == 403 || resp.StatusCode == 429) && (resp.Header.Get("X-RateLimit-Remaining") == "0" || strings.Contains(strings.ToLower(msg), "rate limit")) {
			return fmt.Errorf("github: %s %s: %d rate limit", method, path, resp.StatusCode)
		}
		return fmt.Errorf("github: %s %s: %d %s", method, path, resp.StatusCode, redact.Truncate(redact.String(msg), 200))
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("github: %s %s: bad reply", method, path)
		}
	}
	return nil
}

func (c *Client) repo() string { return "/repos/" + c.Repo }

// Tree lists the file paths of the repo at ref.
func (c *Client) Tree(ctx context.Context, ref string) ([]string, error) {
	var out struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	if err := c.do(ctx, "GET", c.repo()+"/git/trees/"+ref, url.Values{"recursive": {"1"}}, nil, &out); err != nil {
		return nil, err
	}
	if out.Truncated {
		return nil, fmt.Errorf("github: tree of %s is truncated", ref)
	}
	var paths []string
	for _, e := range out.Tree {
		if e.Type == "blob" {
			paths = append(paths, e.Path)
		}
	}
	return paths, nil
}

// File reads one file at ref.
func (c *Client) File(ctx context.Context, path, ref string) ([]byte, string, error) {
	var out struct {
		Content string `json:"content"`
		SHA     string `json:"sha"`
	}
	if err := c.do(ctx, "GET", c.repo()+"/contents/"+path, url.Values{"ref": {ref}}, nil, &out); err != nil {
		return nil, "", err
	}
	b, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(out.Content, "\n", ""))
	if err != nil {
		return nil, "", fmt.Errorf("github: %s: bad content", path)
	}
	return b, out.SHA, nil
}

// Ref returns the commit a branch points at.
func (c *Client) Ref(ctx context.Context, branch string) (string, error) {
	var out struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := c.do(ctx, "GET", c.repo()+"/git/ref/heads/"+branch, nil, nil, &out); err != nil {
		return "", err
	}
	return out.Object.SHA, nil
}

// CreateBranch creates name at sha.
func (c *Client) CreateBranch(ctx context.Context, name, sha string) error {
	return c.do(ctx, "POST", c.repo()+"/git/refs", nil, map[string]string{"ref": "refs/heads/" + name, "sha": sha}, nil)
}

// PutFile commits content to path on branch, replacing the blob sha.
func (c *Client) PutFile(ctx context.Context, branch, path string, content []byte, sha, msg string) error {
	return c.do(ctx, "PUT", c.repo()+"/contents/"+path, nil, map[string]string{
		"message": msg, "content": base64.StdEncoding.EncodeToString(content), "sha": sha, "branch": branch}, nil)
}

// OpenPR opens a pull request and returns its number and URL.
func (c *Client) OpenPR(ctx context.Context, head, base, title, body string) (int, string, error) {
	var out struct {
		Number  int    `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	if err := c.do(ctx, "POST", c.repo()+"/pulls", nil, map[string]string{"head": head, "base": base, "title": title, "body": body}, &out); err != nil {
		return 0, "", err
	}
	return out.Number, out.HTMLURL, nil
}

// AddLabels labels issue or PR n.
func (c *Client) AddLabels(ctx context.Context, n int, labels ...string) error {
	return c.do(ctx, "POST", c.repo()+"/issues/"+strconv.Itoa(n)+"/labels", nil, map[string][]string{"labels": labels}, nil)
}

// Comment comments on issue or PR n.
func (c *Client) Comment(ctx context.Context, n int, body string) error {
	return c.do(ctx, "POST", c.repo()+"/issues/"+strconv.Itoa(n)+"/comments", nil, map[string]string{"body": body}, nil)
}

// PRState is what Warden needs to know about a PR's outcome.
type PRState struct {
	State    string
	Merged   bool
	MergedBy string
	Labels   []string
	ClosedAt time.Time
}

// PR reads pull request n.
func (c *Client) PR(ctx context.Context, n int) (PRState, error) {
	var out struct {
		State    string `json:"state"`
		Merged   bool   `json:"merged"`
		MergedBy *struct {
			Login string `json:"login"`
		} `json:"merged_by"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
		ClosedAt *time.Time `json:"closed_at"`
	}
	if err := c.do(ctx, "GET", c.repo()+"/pulls/"+strconv.Itoa(n), nil, nil, &out); err != nil {
		return PRState{}, err
	}
	st := PRState{State: out.State, Merged: out.Merged}
	if out.MergedBy != nil {
		st.MergedBy = out.MergedBy.Login
	}
	if out.ClosedAt != nil {
		st.ClosedAt = *out.ClosedAt
	}
	for _, l := range out.Labels {
		st.Labels = append(st.Labels, l.Name)
	}
	return st, nil
}
