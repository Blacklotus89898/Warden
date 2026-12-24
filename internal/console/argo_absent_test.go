package console

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

type argoMissingKube struct{ fakeKube }

func (a argoMissingKube) GetJSON(ctx context.Context, path string, q url.Values, out any) error {
	if strings.HasPrefix(path, "/apis/argoproj.io/") {
		return fmt.Errorf("HTTP 404: %w", kube.ErrNotFound)
	}
	return a.fakeKube.GetJSON(ctx, path, q, out)
}

func TestConsoleNamespaceWithoutArgo(t *testing.T) {
	k := argoMissingKube{fakeKube{
		"/api/v1/namespaces/shop/pods":   `{"items":[]}`,
		"/api/v1/namespaces/shop/events": `{"items":[]}`,
	}}
	c := &Console{Kube: k, Metrics: &fakeVM{}, J: fakeJournal{}, Now: func() time.Time { return now }}
	tl, err := c.Timeline(context.Background(), "shop", now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range tl.Errors {
		if strings.HasPrefix(e, "argocd") {
			t.Errorf("Argo CD absent must not be a failure: %v", tl.Errors)
		}
	}
}
