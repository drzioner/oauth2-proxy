package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthURL(t *testing.T) {
	cases := []struct {
		addr string
		path string
		want string
	}{
		{"", "", "http://127.0.0.1:4180/ping"},
		{"0.0.0.0:4180", "/ping", "http://127.0.0.1:4180/ping"},
		{"http://0.0.0.0:4190", "healthz", "http://127.0.0.1:4190/healthz"},
		{":9000", "/ready", "http://127.0.0.1:9000/ready"},
	}
	for _, tc := range cases {
		if got := healthURL(tc.addr, tc.path); got != tc.want {
			t.Errorf("healthURL(%q, %q) = %q, want %q", tc.addr, tc.path, got, tc.want)
		}
	}
}

func TestCheck(t *testing.T) {
	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okServer.Close()
	if err := check(okServer.URL); err != nil {
		t.Errorf("expected ok server to pass, got %v", err)
	}

	failServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failServer.Close()
	if err := check(failServer.URL); err == nil {
		t.Errorf("expected failing server to return error")
	}
}
