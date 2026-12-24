package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/Blacklotus89898/Warden/internal/kube"
	"github.com/Blacklotus89898/Warden/internal/vm"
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

// Without Argo CD the page lists the namespaces that have metrics, and says so.
func TestServicesWithoutArgoListMetricNamespaces(t *testing.T) {
	vmf := fakeVM{by: map[string][]vm.Sample{
		"memory":  {{Labels: map[string]string{"namespace": "shop"}, Value: "0.5"}},
		"traffic": {{Labels: map[string]string{"destination_service_namespace": "web"}, Value: "2"}},
	}}
	b := &Builder{Kube: errKube{fmt.Errorf("HTTP 404: %w", kube.ErrNotFound)}, Metrics: vmf, Kuma: fakeKuma{}}
	v, err := b.Build(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range v.Services {
		got = append(got, s.Namespace)
	}
	if strings.Join(got, ",") != "shop,web" {
		t.Fatalf("services = %v, want shop,web", got)
	}
	if v.Services[0].Signals.Memory == nil || *v.Services[0].Signals.Memory != 0.5 {
		t.Errorf("shop memory signal missing: %+v", v.Services[0].Signals)
	}
	if !strings.Contains(v.Note, "Argo CD") {
		t.Errorf("Note must say the list comes from metrics without Argo CD, got %q", v.Note)
	}
}
