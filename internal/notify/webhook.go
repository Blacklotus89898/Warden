package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Webhook formats.
const (
	FormatJSON  = "json"  // {"title","body","priority","click","actions":[{"label","url"}]}
	FormatSlack = "slack" // Slack incoming webhook: {"text": mrkdwn}
)

// ParseFormat reads WARDEN_WEBHOOK_FORMAT (empty = json).
func ParseFormat(s string) (string, error) {
	switch f := strings.ToLower(strings.TrimSpace(s)); f {
	case "", FormatJSON:
		return FormatJSON, nil
	case FormatSlack:
		return FormatSlack, nil
	default:
		return "", fmt.Errorf("WARDEN_WEBHOOK_FORMAT=%q: want json or slack", s)
	}
}

// Webhook posts the same redacted push ntfy gets to one operator-set URL
// (Homelab ADR 0011 amendment 2026-12-30 (2)). The URL is a credential (a
// Slack webhook URL is), so it comes from a mounted file, re-read on every
// send, and never appears in an error.
type Webhook struct {
	URLFile string // empty = off
	Format  string
	HTTP    *http.Client
}

type jsonAction struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type jsonPush struct {
	Title    string       `json:"title"`
	Body     string       `json:"body"`
	Priority string       `json:"priority,omitempty"`
	Click    string       `json:"click,omitempty"`
	Actions  []jsonAction `json:"actions,omitempty"`
}

// Send posts p. A no-op when URLFile is empty.
func (w Webhook) Send(ctx context.Context, p Push) error {
	if w.URLFile == "" {
		return nil
	}
	raw, err := os.ReadFile(w.URLFile)
	if err != nil {
		return errors.New("webhook: URL file unreadable")
	}
	target := strings.TrimSpace(string(raw))
	if err := checkURL(target); err != nil {
		return err
	}
	var body any
	if w.Format == FormatSlack {
		body = map[string]string{"text": slackText(p)}
	} else {
		jp := jsonPush{Title: p.Title, Body: p.Body, Priority: p.Priority, Click: p.Click}
		for _, a := range p.Actions {
			if a.Label != "" && a.URL != "" {
				jp.Actions = append(jp.Actions, jsonAction(a))
			}
		}
		body = jp
	}
	buf, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(buf))
	if err != nil {
		return errors.New("webhook: bad URL")
	}
	req.Header.Set("Content-Type", "application/json")
	hc := http.Client{Timeout: 15 * time.Second}
	if w.HTTP != nil {
		hc = *w.HTTP
	}
	// A redirect could send the digest somewhere the operator didn't choose.
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := hc.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			if ue.Timeout() {
				return errors.New("webhook: timed out")
			}
			return fmt.Errorf("webhook: %s failed", ue.Op) // ue.Err can name the host
		}
		return errors.New("webhook: request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("webhook: HTTP %d", resp.StatusCode)
	}
	return nil
}

// checkURL admits https anywhere and plain http only to in-cluster services.
func checkURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return errors.New("webhook: URL must be absolute")
	}
	h := strings.ToLower(u.Hostname())
	switch {
	case u.Scheme == "https":
		return nil
	case u.Scheme == "http" && (strings.HasSuffix(h, ".svc") || strings.HasSuffix(h, ".svc.cluster.local")):
		return nil
	default:
		return errors.New("webhook: URL must be https (http only to a cluster .svc)")
	}
}

var (
	slackEsc    = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	slackURLEsc = strings.NewReplacer("|", "%7C", "<", "%3C", ">", "%3E", " ", "%20")
)

// slackText renders p as mrkdwn. Alert text is untrusted: escaping &, < and >
// keeps it from forming Slack links or mentions.
func slackText(p Push) string {
	var b strings.Builder
	b.WriteString("*" + slackEsc.Replace(p.Title) + "*\n" + slackEsc.Replace(p.Body))
	var links []string
	for _, a := range p.Actions {
		if a.Label != "" && a.URL != "" {
			links = append(links, "<"+slackURLEsc.Replace(a.URL)+"|"+slackEsc.Replace(a.Label)+">")
		}
	}
	if len(links) > 0 {
		b.WriteString("\n" + strings.Join(links, " · "))
	}
	return b.String()
}

// Sender is one notification channel.
type Sender interface {
	Send(ctx context.Context, p Push) error
}

// Multi sends to every channel, so one failing doesn't silence the others.
type Multi []Sender

// Send posts p everywhere and joins the errors.
func (m Multi) Send(ctx context.Context, p Push) error {
	var errs []error
	for _, s := range m {
		if err := s.Send(ctx, p); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
