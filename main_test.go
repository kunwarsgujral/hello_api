package main

import (
	"context"
	"errors"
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
		{"/readyz", `"status":"ready"`, 200},
		{"/messages", "no database", 503},
		{"/missing", "", 404},
	} {
		rec := httptest.NewRecorder()
		newHandler(testConfig, nil).ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("GET %s = %d %q", tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestMetrics(t *testing.T) {
	h := newHandler(testConfig, nil)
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

type fakeStore struct {
	messages []message
	err      error
}

func (f *fakeStore) Ready(context.Context) error             { return f.err }
func (f *fakeStore) List(context.Context) ([]message, error) { return f.messages, f.err }
func (f *fakeStore) Add(_ context.Context, text string) (message, error) {
	m := message{ID: int64(len(f.messages) + 1), Text: text}
	if f.err == nil {
		f.messages = append(f.messages, m)
	}
	return m, f.err
}

func TestAddMessage(t *testing.T) {
	for _, tc := range []struct {
		name, key, body string
		keys            []string
		err             error
		code            int
	}{
		{"first key", "old", `{"text":"hi"}`, []string{"old", "new"}, nil, 201},
		{"second key", "new", `{"text":"hi"}`, []string{"old", "new"}, nil, 201},
		{"wrong key", "nope", `{"text":"hi"}`, []string{"old", "new"}, nil, 401},
		{"no key sent", "", `{"text":"hi"}`, []string{"old"}, nil, 401},
		{"no keys configured", "", `{"text":"hi"}`, nil, nil, 401},
		{"empty text", "old", `{"text":"  "}`, []string{"old"}, nil, 400},
		{"too long", "old", `{"text":"` + strings.Repeat("a", 501) + `"}`, []string{"old"}, nil, 400},
		{"not JSON", "old", `hi`, []string{"old"}, nil, 400},
		{"database down", "old", `{"text":"hi"}`, []string{"old"}, errors.New("down"), 503},
	} {
		store := &fakeStore{err: tc.err}
		req := httptest.NewRequest("POST", "/messages", strings.NewReader(tc.body))
		req.Header.Set("X-API-Key", tc.key)
		rec := httptest.NewRecorder()
		newHandler(config{APIKeys: tc.keys}, store).ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Errorf("%s: got %d %s, want %d", tc.name, rec.Code, rec.Body, tc.code)
		}
		if saved := len(store.messages) == 1; saved != (tc.code == 201) {
			t.Errorf("%s: saved = %v", tc.name, saved)
		}
	}
}

func TestDatabaseDown(t *testing.T) {
	h := newHandler(testConfig, &fakeStore{err: errors.New("down")})
	for path, code := range map[string]int{"/healthz": 200, "/readyz": 503, "/messages": 503, "/": 200} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != code {
			t.Errorf("GET %s: got %d, want %d", path, rec.Code, code)
		}
	}
}
