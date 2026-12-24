package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const base = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: linkding
  namespace: linkding
spec:
  template:
    spec:
      containers:
        - name: app
          image: ghcr.io/example/linkding:1.36.0
          resources:
            limits:
              memory: 256Mi
`

const rules = `enabled: true
rules:
  - fix: raise-memory
    namespaces: [linkding]
    ceiling: 512Mi
`

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	r := write(t, dir, "rules.yaml", rules)
	b := write(t, dir, "base.yaml", base)
	ok := write(t, dir, "ok.yaml", strings.Replace(base, "256Mi", "384Mi", 1))
	high := write(t, dir, "high.yaml", strings.Replace(base, "256Mi", "1Gi", 1))
	path := "services/linkding/deployment.yaml"
	for _, tc := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"valid raise", []string{"-rules", r, "-path", path, "-base", b, "-head", ok}, 0, "ok: raise-memory linkding/linkding 256Mi → 384Mi"},
		{"above ceiling", []string{"-rules", r, "-path", path, "-base", b, "-head", high}, 1, "refused: "},
		{"missing flag", []string{"-rules", r, "-path", path, "-base", b}, 2, ""},
		{"unreadable rules", []string{"-rules", filepath.Join(dir, "none"), "-path", path, "-base", b, "-head", ok}, 1, "refused: "},
		{"rules off", []string{"-rules", write(t, dir, "off.yaml", strings.Replace(rules, "true", "false", 1)), "-path", path, "-base", b, "-head", ok}, 1, "refused: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := run(tc.args, &out); code != tc.code || !strings.Contains(out.String(), tc.out) {
				t.Errorf("code %d, out %q; want %d, %q", code, out.String(), tc.code, tc.out)
			}
		})
	}
}
