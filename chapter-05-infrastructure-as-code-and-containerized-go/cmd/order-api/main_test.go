package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadiness(t *testing.T) {
	for _, tc := range []struct {
		ready bool
		want  int
	}{{true, 204}, {false, 503}} {
		r := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		w := httptest.NewRecorder()
		handler(func() bool { return tc.ready }).ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("ready=%v: got %d, want %d", tc.ready, w.Code, tc.want)
		}
	}
}
