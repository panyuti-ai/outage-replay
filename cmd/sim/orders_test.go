package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGateNeedsEnoughStores(t *testing.T) {
	left, leave := context.WithCancel(context.Background())
	leave()
	var good, gone []string
	for range 2 {
		s := httptest.NewServer(keep(context.Background(), 0))
		defer s.Close()
		good = append(good, s.Listener.Addr().String())
		s = httptest.NewServer(keep(left, 0))
		defer s.Close()
		gone = append(gone, s.Listener.Addr().String())
	}
	for _, c := range []struct {
		stores []string
		want   int
	}{
		{good, 200},
		{append(gone[:1:1], good...), 200},
		{append(gone[:1:1], good[0]), 503}, // two answer, one of them is leaving
		{good[:1], 503},
		{nil, 503},
	} {
		w := httptest.NewRecorder()
		gate{stores: func() []string { return c.stores }, need: 2, http: http.DefaultClient}.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != c.want {
			t.Errorf("%d stores: got %d, want %d", len(c.stores), w.Code, c.want)
		}
	}
}

func TestUnpack(t *testing.T) {
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	zip.Write([]byte("order order"))
	zip.Close()
	r := httptest.NewRequest("POST", "/", &packed)
	r.Header.Set("Content-Encoding", "gzip")
	if got, err := unpack(r); err != nil || string(got) != "order order" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestPush(t *testing.T) {
	for code, want := range map[int]bool{200: true, 503: false} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		defer s.Close()
		if got := push(&http.Client{Timeout: time.Second}, s.URL, []byte("x")); got != want {
			t.Errorf("answer %d: got %v", code, got)
		}
	}
}
