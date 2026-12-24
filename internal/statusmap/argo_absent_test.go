package statusmap

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

type argoErrKube struct {
	*fakeKube
	err error
}

func (a argoErrKube) GetJSON(ctx context.Context, path string, q url.Values, out any) error {
	if strings.HasPrefix(path, "/apis/argoproj.io/") {
		return a.err
	}
	return a.fakeKube.GetJSON(ctx, path, q, out)
}

func TestMapWithoutArgo(t *testing.T) {
	for _, tc := range []struct {
		err     error
		wantErr bool
	}{{fmt.Errorf("HTTP 404: %w", kube.ErrNotFound), false}, {errors.New("HTTP 403"), true}} {
		fk := &fakeKube{resp: map[string]string{"/api/v1/nodes": fmt.Sprintf(nodesJSON, "True")}}
		b := &Builder{Kube: argoErrKube{fk, tc.err}, Metrics: fakeVM{}, Now: func() time.Time { return now }}
		m, err := b.Build(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if got := len(m.Errors) > 0; got != tc.wantErr {
			t.Errorf("%v: errors %v, want error %v", tc.err, m.Errors, tc.wantErr)
		}
	}
}
