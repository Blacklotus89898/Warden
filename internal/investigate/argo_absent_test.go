package investigate

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

const appsPath = "/apis/argoproj.io/v1alpha1/namespaces/argocd/applications"

// argoKube answers like fakeKube, except the Argo CD list fails with err.
type argoKube struct {
	*fakeKube
	err error
}

func (a argoKube) GetJSON(ctx context.Context, path string, q url.Values, out any) error {
	if path == appsPath {
		return a.err
	}
	return a.fakeKube.GetJSON(ctx, path, q, out)
}

func TestArgoNotInstalledIsSkipped(t *testing.T) {
	iv, k, _ := harness()
	iv.Kube = argoKube{k, fmt.Errorf("kube: GET %s: HTTP 404: %w", appsPath, kube.ErrNotFound)}
	b := iv.Run(context.Background(), "inv_1", crashAlert())
	if _, bad := b.Errors["argocd"]; bad {
		t.Errorf("Argo CD absent must not be an error: %v", b.Errors)
	}
	if b.Skipped["argocd"] != "Argo CD not installed" {
		t.Errorf("skipped = %v", b.Skipped)
	}
	if _, d := b.Digest(); !strings.Contains(d, "Skipped: argocd (Argo CD not installed)") {
		t.Errorf("digest has no skip line:\n%s", d)
	}
}

func TestArgoForbiddenStillErrors(t *testing.T) {
	iv, k, _ := harness()
	iv.Kube = argoKube{k, errors.New("kube: GET apps: HTTP 403: forbidden")}
	b := iv.Run(context.Background(), "inv_1", crashAlert())
	if b.Errors["argocd"] == "" || b.Skipped["argocd"] != "" {
		t.Errorf("a 403 is an error: errors %v skipped %v", b.Errors, b.Skipped)
	}
}
