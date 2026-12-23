package vm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func serve(t *testing.T, path, body string, check func(*http.Request)) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("path = %s, want %s", r.URL.Path, path)
		}
		if check != nil {
			check(r)
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &Client{Base: srv.URL + "/", HTTP: srv.Client()}
}

func TestQuerySortsAndCaps(t *testing.T) {
	c := serve(t, "/api/v1/query", `{"status":"success","data":{"result":[
		{"metric":{"pod":"b"},"value":[1,"2"]},
		{"metric":{"pod":"a"},"value":[1,"1"]},
		{"metric":{"pod":"c"},"value":[1,"3"]}]}}`, func(r *http.Request) {
		if r.URL.Query().Get("query") != `up{job="x"}` {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
	})
	s, err := c.Query(context.Background(), `up{job="x"}`, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 2 || s[0].Labels["pod"] != "a" || s[0].Value != "1" || s[1].Labels["pod"] != "b" {
		t.Errorf("samples = %+v, want a then b", s)
	}
}

func TestQueryErrors(t *testing.T) {
	for name, body := range map[string]string{
		"error status": `{"status":"error","error":"bad expr"}`,
		"not json":     `<html>`,
	} {
		c := serve(t, "/api/v1/query", body, nil)
		if _, err := c.Query(context.Background(), "x", 0); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestQueryRangeDropsBadPoints(t *testing.T) {
	start := time.Unix(1000, 0)
	c := serve(t, "/api/v1/query_range", `{"status":"success","data":{"result":[
		{"metric":{"svc":"grove"},"values":[[1000,"1.5"],[1060,"NaN"],[1120,"+Inf"],[1180,"x"],[1240,"2"]]}]}}`,
		func(r *http.Request) {
			q := r.URL.Query()
			if q.Get("start") != "1000" || q.Get("end") != "4600" || q.Get("step") != "60s" {
				t.Errorf("range query = %q", r.URL.RawQuery)
			}
		})
	s, err := c.QueryRange(context.Background(), "x", start, start.Add(time.Hour), time.Minute, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 1 || len(s[0].Points) != 2 || s[0].Points[0] != [2]float64{1000, 1.5} || s[0].Points[1] != [2]float64{1240, 2} {
		t.Errorf("series = %+v, want only the two numeric points", s)
	}
}

func TestQueryRangeError(t *testing.T) {
	c := serve(t, "/api/v1/query_range", `{"status":"error","error":"too many points"}`, nil)
	if _, err := c.QueryRange(context.Background(), "x", time.Unix(0, 0), time.Unix(60, 0), time.Minute, 0); err == nil {
		t.Error("want an error")
	}
}
