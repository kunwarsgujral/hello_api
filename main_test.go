package main

import (
	"log/slog"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

var testConfig = config{Environment: "test", Greeting: "Hi from the test"}

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		path, body string
		code       int
	}{
		{"/", `"message":"Hi from the test"`, 200},
		{"/", `"environment":"test"`, 200},
		{"/healthz", `"status":"ok"`, 200},
		{"/missing", "", 404},
	} {
		rec := httptest.NewRecorder()
		newHandler(testConfig).ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("GET %s = %d %q", tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestMetrics(t *testing.T) {
	h := newHandler(testConfig)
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

func TestLoadConfig(t *testing.T) {
	t.Setenv("ENVIRONMENT", "prod")
	t.Setenv("GREETING", "")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("API_KEYS", "old, new,")
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if want := (config{Environment: "prod", Greeting: "Hello!", LogLevel: slog.LevelDebug, APIKeys: []string{"old", "new"}}); !reflect.DeepEqual(cfg, want) {
		t.Errorf("got %+v, want %+v", cfg, want)
	}

	t.Setenv("LOG_LEVEL", "loud")
	if _, err := loadConfig(); err == nil {
		t.Error("invalid LOG_LEVEL was accepted")
	}
}

func TestPrivate(t *testing.T) {
	for _, tc := range []struct {
		name, header string
		keys         []string
		code         int
	}{
		{"first key", "old", []string{"old", "new"}, 200},
		{"second key", "new", []string{"old", "new"}, 200},
		{"wrong key", "nope", []string{"old", "new"}, 401},
		{"no key sent", "", []string{"old"}, 401},
		{"no keys configured", "", nil, 401},
	} {
		req := httptest.NewRequest("GET", "/private", nil)
		req.Header.Set("X-API-Key", tc.header)
		rec := httptest.NewRecorder()
		newHandler(config{APIKeys: tc.keys}).ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Errorf("%s: got %d, want %d", tc.name, rec.Code, tc.code)
		}
	}
}
