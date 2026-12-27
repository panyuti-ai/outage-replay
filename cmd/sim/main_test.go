package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestVisit(t *testing.T) {
	shop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer shop.Close()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer broken.Close()
	closed := httptest.NewServer(nil)
	closed.Close()

	for want, address := range map[string]string{
		"ok":              shop.Listener.Addr().String(),
		"FAIL answer":     broken.Listener.Addr().String(),
		"FAIL connection": closed.Listener.Addr().String(),
	} {
		host, port, _ := net.SplitHostPort(address)
		if got := visit(host, port); got != want {
			t.Errorf("visit(%s) = %q, want %q", address, got, want)
		}
	}
	if got := visit("shop.invalid", "80"); got != "FAIL name lookup" {
		t.Errorf("unknown name: got %q", got)
	}
}

func TestDo(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" || r.URL.Path != "/api/v1/events" {
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer api.Close()
	for token, want := range map[string]int{"secret": 200, "wrong": 403} {
		c := client{base: api.URL, token: token, http: api.Client()}
		if got, err := c.do("GET", "/api/v1/events", "", nil); err != nil || got != want {
			t.Errorf("token %q: got %d, %v, want %d", token, got, err, want)
		}
	}
}

func TestEnv(t *testing.T) {
	t.Setenv("MACHINES", "7")
	os.Unsetenv("EVERY")
	if n, d := number("MACHINES", 1), pause("EVERY", time.Second); n != 7 || d != time.Second {
		t.Errorf("got %d and %v", n, d)
	}
}
