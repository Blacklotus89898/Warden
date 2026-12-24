package gh

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const repo = "Blacklotus89898/Homelab"

type call struct{ method, path, body string }

func server(t *testing.T, status int, reply string) (*Client, *[]call) {
	var calls []call
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer s3cret-token" {
			t.Errorf("auth header = %q", r.Header.Get("Authorization"))
		}
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, call{r.Method, r.URL.RequestURI(), string(b)})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(ts.Close)
	return &Client{Repo: repo, Token: "s3cret-token", BaseURL: ts.URL}, &calls
}

func TestCalls(t *testing.T) {
	ctx := context.Background()
	c, calls := server(t, 200, `{"tree":[{"path":"services/a/d.yaml","type":"blob"},{"path":"services","type":"tree"}],
	"content":"`+base64.StdEncoding.EncodeToString([]byte("kind: X\n"))+`","sha":"f1","object":{"sha":"c0"},
	"number":12,"html_url":"https://github.com/x/pull/12","state":"closed","merged":true,"merged_by":{"login":"github-actions[bot]"},"labels":[{"name":"warden"}],"closed_at":"2026-12-23T10:00:00Z"}`)
	paths, err := c.Tree(ctx, "main")
	if err != nil || len(paths) != 1 || paths[0] != "services/a/d.yaml" {
		t.Fatalf("tree %v %v", paths, err)
	}
	b, sha, err := c.File(ctx, "services/a/d.yaml", "main")
	if err != nil || string(b) != "kind: X\n" || sha != "f1" {
		t.Fatalf("file %q %q %v", b, sha, err)
	}
	if s, err := c.Ref(ctx, "main"); err != nil || s != "c0" {
		t.Fatalf("ref %q %v", s, err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(c.CreateBranch(ctx, "warden/raise-memory/a/d-1", "c0"))
	must(c.PutFile(ctx, "warden/raise-memory/a/d-1", "services/a/d.yaml", []byte("kind: Y\n"), "f1", "fix"))
	n, url, err := c.OpenPR(ctx, "warden/raise-memory/a/d-1", "main", "t", "b")
	if err != nil || n != 12 || url == "" {
		t.Fatalf("pr %d %q %v", n, url, err)
	}
	must(c.AddLabels(ctx, 12, "warden", "warden:pre-approved"))
	must(c.Comment(ctx, 12, "again"))
	st, err := c.PR(ctx, 12)
	if err != nil || !st.Merged || st.MergedBy != "github-actions[bot]" || st.Labels[0] != "warden" || st.ClosedAt.IsZero() {
		t.Fatalf("pr state %+v %v", st, err)
	}
	want := []string{
		"GET /repos/" + repo + "/git/trees/main?recursive=1",
		"GET /repos/" + repo + "/contents/services/a/d.yaml?ref=main",
		"GET /repos/" + repo + "/git/ref/heads/main",
		"POST /repos/" + repo + "/git/refs",
		"PUT /repos/" + repo + "/contents/services/a/d.yaml",
		"POST /repos/" + repo + "/pulls",
		"POST /repos/" + repo + "/issues/12/labels",
		"POST /repos/" + repo + "/issues/12/comments",
		"GET /repos/" + repo + "/pulls/12",
	}
	for i, w := range want {
		if got := (*calls)[i].method + " " + (*calls)[i].path; got != w {
			t.Errorf("call %d = %s, want %s", i, got, w)
		}
	}
	var put map[string]string
	_ = json.Unmarshal([]byte((*calls)[4].body), &put)
	if put["branch"] != "warden/raise-memory/a/d-1" || put["sha"] != "f1" || put["content"] != base64.StdEncoding.EncodeToString([]byte("kind: Y\n")) {
		t.Errorf("put body = %v", put)
	}
	var ref map[string]string
	_ = json.Unmarshal([]byte((*calls)[3].body), &ref)
	if ref["ref"] != "refs/heads/warden/raise-memory/a/d-1" || ref["sha"] != "c0" {
		t.Errorf("ref body = %v", ref)
	}
}

func TestErrorsNeverCarryTheToken(t *testing.T) {
	c, _ := server(t, 401, `{"message":"Bad credentials s3cret-token"}`)
	_, _, err := c.File(context.Background(), "x.yaml", "main")
	if err == nil || strings.Contains(err.Error(), "s3cret-token") || !strings.Contains(err.Error(), "401") {
		t.Fatalf("err = %v", err)
	}
	c, _ = server(t, 403, `{"message":"API rate limit exceeded for user"}`)
	if _, err := c.Ref(context.Background(), "main"); err == nil || !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("err = %v", err)
	}
}

func TestRefusedBeforeTheNetwork(t *testing.T) {
	c, calls := server(t, 200, `{}`)
	if _, _, err := c.File(context.Background(), "../../user", "main"); err == nil {
		t.Error("climbing path must be refused")
	}
	c.Repo = "Blacklotus89898/Warden/../Homelab"
	if _, err := c.Tree(context.Background(), "main"); err == nil {
		t.Error("bad repo must be refused")
	}
	if len(*calls) != 0 {
		t.Errorf("refused calls reached the network: %v", *calls)
	}
}
