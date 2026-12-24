package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		path, body string
		code       int
	}{
		{"/", "Hello from Argo CD!", 200},
		{"/healthz", `"status":"ok"`, 200},
		{"/missing", "", 404},
	} {
		rec := httptest.NewRecorder()
		newHandler().ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("GET %s = %d %q", tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestMetrics(t *testing.T) {
	h := newHandler()
	for _, path := range []string{"/", "/no-such-page-1", "/no-such-page-2"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}

	rec := httptest.NewRecorder()
	newMetricsHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`http_request_duration_seconds_count{code="200",method="GET",route="/"}`,
		`http_request_duration_seconds_count{code="404",method="other",route="unmatched"}`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %s", want)
		}
	}
	if strings.Contains(body, "no-such-page") {
		t.Error("raw URL leaked into metric labels")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if rec.Code != 404 {
		t.Errorf("public port serves /metrics: %d", rec.Code)
	}
}
