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
		{"/", "Hello, World!", 200},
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
