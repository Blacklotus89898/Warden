package notify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

var ctx = context.Background()

func urlFile(t *testing.T, url string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "url")
	if err := os.WriteFile(p, []byte(url+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

var push = Push{
	Title: "KubePodCrashLooping · grove", Body: "pod grove-1 restarted 5 times", Priority: "high",
	Click:   "https://warden.lab.home/console#/inv/inv_1",
	Actions: []Action{{Label: "Investigation", URL: "https://warden.lab.home/console#/inv/inv_1"}, {Label: "", URL: "x"}},
}

func TestWebhookJSON(t *testing.T) {
	var got map[string]any
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("%s %s", r.Method, r.Header.Get("Content-Type"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
	}))
	defer srv.Close()
	w := Webhook{URLFile: urlFile(t, srv.URL+"/hook/secret"), Format: FormatJSON, HTTP: srv.Client()}
	if err := w.Send(ctx, push); err != nil {
		t.Fatal(err)
	}
	if got["title"] != push.Title || got["body"] != push.Body || got["priority"] != "high" || got["click"] != push.Click {
		t.Errorf("payload = %v", got)
	}
	acts, _ := got["actions"].([]any)
	if len(acts) != 1 {
		t.Errorf("actions = %v, want the one with a label and URL", got["actions"])
	}
}

func TestWebhookSlackEscapesAlertText(t *testing.T) {
	var got map[string]string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
	}))
	defer srv.Close()
	w := Webhook{URLFile: urlFile(t, srv.URL), Format: FormatSlack, HTTP: srv.Client()}
	p := push
	p.Body = "see <https://evil.example|your login> & retry"
	p.Actions = []Action{{Label: "What <changed>", URL: "https://warden.lab.home/console#/ns/a|b>c"}}
	if err := w.Send(ctx, p); err != nil {
		t.Fatal(err)
	}
	text := got["text"]
	if strings.Contains(text, "<https://evil") {
		t.Errorf("alert text became a Slack link: %q", text)
	}
	for _, want := range []string{"*KubePodCrashLooping · grove*", "&lt;https://evil.example|your login&gt; &amp; retry",
		"<https://warden.lab.home/console#/ns/a%7Cb%3Ec|What &lt;changed&gt;>"} {
		if !strings.Contains(text, want) {
			t.Errorf("text %q lacks %q", text, want)
		}
	}
}

func TestWebhookRereadsTheURLFile(t *testing.T) {
	var a, b atomic.Int32
	sa := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { a.Add(1) }))
	defer sa.Close()
	sb := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { b.Add(1) }))
	defer sb.Close()
	f := urlFile(t, sa.URL)
	w := Webhook{URLFile: f, Format: FormatJSON, HTTP: sa.Client()} // same test CA for both
	_ = w.Send(ctx, push)
	if err := os.WriteFile(f, []byte(sb.URL), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.Send(ctx, push); err != nil {
		t.Fatal(err)
	}
	if a.Load() != 1 || b.Load() != 1 {
		t.Errorf("sends a=%d b=%d, want 1 each (rotation without restart)", a.Load(), b.Load())
	}
}

func TestWebhookDoesNotFollowRedirects(t *testing.T) {
	var hit atomic.Int32
	target := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Add(1) }))
	defer target.Close()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	w := Webhook{URLFile: urlFile(t, srv.URL), Format: FormatJSON, HTTP: srv.Client()}
	if err := w.Send(ctx, push); err == nil {
		t.Error("a redirect counted as delivered")
	}
	if hit.Load() != 0 {
		t.Error("followed the redirect")
	}
}

func TestWebhookErrorsNeverHoldTheURL(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	w := Webhook{URLFile: urlFile(t, srv.URL+"/T000/B000/s3cr3t"), Format: FormatSlack, HTTP: srv.Client()}
	err := w.Send(ctx, push)
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("err = %v, want HTTP 500", err)
	}
	srv.Close() // now the connection fails
	err = w.Send(ctx, push)
	if err == nil || strings.Contains(err.Error(), "s3cr3t") || strings.Contains(err.Error(), "127.0.0.1") {
		t.Errorf("err = %v, want a failure without the URL", err)
	}
}

func TestWebhookURLRules(t *testing.T) {
	for _, ok := range []string{"https://hooks.slack.com/services/x", "http://relay.monitoring.svc:8080/x",
		"http://relay.monitoring.svc.cluster.local/x"} {
		if err := checkURL(ok); err != nil {
			t.Errorf("checkURL(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"", "http://example.com/x", "ftp://x/y", "https://", "javascript:alert(1)", "http://evil.svc.example.com/x"} {
		if err := checkURL(bad); err == nil {
			t.Errorf("checkURL(%q) accepted", bad)
		}
	}
}

func TestWebhookOffAndMissingFile(t *testing.T) {
	if err := (Webhook{}).Send(ctx, push); err != nil {
		t.Errorf("no URLFile: %v, want a no-op", err)
	}
	err := Webhook{URLFile: filepath.Join(t.TempDir(), "missing"), Format: FormatJSON}.Send(ctx, push)
	if err == nil {
		t.Error("an unreadable URL file was not an error")
	}
}

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]string{"": FormatJSON, "json": FormatJSON, "slack": FormatSlack, " Slack ": FormatSlack} {
		if got, err := ParseFormat(in); err != nil || got != want {
			t.Errorf("ParseFormat(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := ParseFormat("teams"); err == nil {
		t.Error("teams accepted")
	}
}

type fake struct {
	n   int
	err error
}

func (f *fake) Send(context.Context, Push) error { f.n++; return f.err }

func TestMultiSendsToAllAndJoinsErrors(t *testing.T) {
	a, b, c := &fake{}, &fake{err: errors.New("webhook: HTTP 500")}, &fake{}
	err := Multi{a, b, c}.Send(ctx, push)
	if a.n != 1 || b.n != 1 || c.n != 1 {
		t.Errorf("sends = %d %d %d, want 1 each", a.n, b.n, c.n)
	}
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("err = %v", err)
	}
	if err := (Multi{a, c}).Send(ctx, push); err != nil {
		t.Errorf("all ok: %v", err)
	}
}
