package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// store keeps orders in memory and needs a while to write them down before it can leave.
func store(work, flush time.Duration) {
	leaving, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	http.Handle("/", keep(leaving, work))
	go func() { log.Fatal(http.ListenAndServe(":8080", nil)) }()
	log.Print("taking orders")
	<-leaving.Done()
	log.Printf("told to leave, writing down my orders first (%s)", flush)
	time.Sleep(flush)
}

func keep(leaving context.Context, work time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if leaving.Err() != nil {
			http.Error(w, "leaving", http.StatusServiceUnavailable)
			return
		}
		io.Copy(io.Discard, r.Body)
		time.Sleep(work)
	})
}

// gate takes orders from customers and partners. An order counts once enough stores have it.
type gate struct {
	stores func() []string
	need   int
	http   *http.Client
}

func newGate(address string, need int) gate {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		log.Fatal(err)
	}
	return gate{need: need, http: &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{MaxIdleConnsPerHost: 100}},
		stores: func() []string {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			ips, _ := net.DefaultResolver.LookupHost(ctx, host)
			for i := range ips {
				ips[i] = net.JoinHostPort(ips[i], port)
			}
			return ips
		}}
}

func (g gate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	stores := g.stores()
	if len(stores) < g.need {
		http.Error(w, fmt.Sprintf("%d stores, need %d", len(stores), g.need), http.StatusServiceUnavailable)
		return
	}
	order, err := unpack(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if saved := g.save(stores, order); saved < g.need {
		http.Error(w, fmt.Sprintf("saved %d times, need %d", saved, g.need), http.StatusServiceUnavailable)
	}
}

// unpack holds the whole order in memory, as a proxy that has to look inside does.
func unpack(r *http.Request) ([]byte, error) {
	if r.Header.Get("Content-Encoding") != "gzip" {
		return io.ReadAll(r.Body)
	}
	packed, err := gzip.NewReader(r.Body)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(packed)
}

// save sends the order to every store and returns as soon as enough of them have it.
func (g gate) save(stores []string, order []byte) int {
	done := make(chan bool, len(stores))
	for _, address := range stores {
		go func() {
			res, err := g.http.Post("http://"+address, "application/octet-stream", bytes.NewReader(order[:min(len(order), 1024)]))
			if err == nil {
				res.Body.Close()
			}
			done <- err == nil && res.StatusCode == http.StatusOK
		}()
	}
	saved := 0
	for range stores {
		if <-done {
			saved++
		}
		if saved == g.need {
			break
		}
	}
	return saved
}

// feed stands for partners that keep every unsent batch and push harder the further they fall behind.
func feed(url string, every time.Duration, most, size int) {
	var packed bytes.Buffer
	zip := gzip.NewWriter(&packed)
	io.Copy(zip, strings.NewReader(strings.Repeat("order ", size/6)))
	zip.Close()

	var waiting, sending atomic.Int64
	go func() {
		for range time.Tick(every) {
			waiting.Add(1)
		}
	}()
	go func() {
		for range time.Tick(5 * time.Second) {
			log.Printf("waiting %d", waiting.Load())
		}
	}()
	c := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	for range time.Tick(20 * time.Millisecond) {
		for sending.Load() < min(int64(most), waiting.Load()) {
			sending.Add(1)
			go func() {
				defer sending.Add(-1)
				if push(c, url, packed.Bytes()) {
					waiting.Add(-1)
				} else {
					time.Sleep(time.Second)
				}
			}()
		}
	}
}

func push(c *http.Client, url string, batch []byte) bool {
	req, err := http.NewRequest("POST", url, bytes.NewReader(batch))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Encoding", "gzip")
	res, err := c.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}
