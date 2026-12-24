package kube

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetWrapsNotFound(t *testing.T) {
	for code, want := range map[int]bool{http.StatusNotFound: true, http.StatusForbidden: false} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }))
		c := &Client{Base: srv.URL, HTTP: srv.Client()}
		_, err := c.Get(context.Background(), "/api/v1/nodes", nil)
		srv.Close()
		if err == nil || errors.Is(err, ErrNotFound) != want {
			t.Errorf("HTTP %d: err = %v, errors.Is(ErrNotFound) want %v", code, err, want)
		}
	}
}
