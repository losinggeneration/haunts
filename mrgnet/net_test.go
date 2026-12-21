package mrgnet

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func useServer(t *testing.T, h http.Handler) {
	t.Helper()
	srv := httptest.NewServer(h)
	old := Host
	Host = srv.URL
	t.Cleanup(func() {
		srv.Close()
		Host = old
	})
}

func TestDoActionErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"not found", http.NotFound, "404"},
		{"message from the server", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "no such thing", http.StatusForbidden)
		}, "no such thing"},
		{"a web page", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("<html>hello</html>"))
		}, "gzip"},
		{"nothing", func(w http.ResponseWriter, r *http.Request) {}, "EOF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useServer(t, tc.handler)
			var resp StatusResponse
			err := DoAction("status", StatusRequest{}, &resp)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want one with %q", err, tc.want)
			}
		})
	}

	t.Run("no server", func(t *testing.T) {
		srv := httptest.NewServer(nil)
		srv.Close()
		old := Host
		Host = srv.URL
		defer func() { Host = old }()
		var resp StatusResponse
		if err := DoAction("status", StatusRequest{}, &resp); err == nil {
			t.Error("got no error")
		}
	})
}

func TestRandomId(t *testing.T) {
	if a, b := RandomId(), RandomId(); a == b || a <= 0 || b <= 0 {
		t.Errorf("got %d and %d", a, b)
	}
}
