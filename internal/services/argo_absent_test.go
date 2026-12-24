package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/kube"
)

type errKube struct{ err error }

func (e errKube) GetJSON(context.Context, string, url.Values, any) error { return e.err }

func TestServicesWithoutArgo(t *testing.T) {
	b := &Builder{Kube: errKube{fmt.Errorf("HTTP 404: %w", kube.ErrNotFound)}, Metrics: fakeVM{}, Kuma: fakeKuma{}}
	v, err := b.Build(context.Background())
	if err != nil {
		t.Fatalf("Argo CD absent must not fail the page: %v", err)
	}
	if len(v.Errors) != 0 {
		t.Errorf("Argo CD absent is not a page error: %v", v.Errors)
	}
	b.Kube = errKube{errors.New("HTTP 403: forbidden")}
	if _, err := b.Build(context.Background()); err == nil {
		t.Error("a 403 must still fail")
	}
}
