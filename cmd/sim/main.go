// sim plays the parts of a cluster under test: the shop, its users and the machines.
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const account = "/var/run/secrets/kubernetes.io/serviceaccount/"

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: sim web|user|agent|fill|reach|policy|store|gate|feed")
	}
	switch os.Args[1] {
	case "web":
		http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "hello") })
		log.Fatal(http.ListenAndServe(":8080", nil))
	case "user":
		user(env("SHOP", "web.shop.svc.cluster.local:8080"))
	case "agent":
		agents(number("MACHINES", 100), pause("EVERY", 5*time.Second), env("LIST", "/api/v1/events"))
	case "fill":
		fill(env("NAMESPACE", "batch"), number("EVENTS", 60000), number("BYTES", 1000))
	case "reach":
		c := api()
		c.http.Timeout = 5 * time.Second
		if code, err := c.do("GET", "/version", "", nil); err != nil || code != http.StatusOK {
			log.Fatalf("no answer from the API: %d %v", code, err)
		}
	case "policy":
		policy(env("HOST", "policy.policy.svc"), env("CONFIGURATION", "policy"))
	case "store":
		store(pause("WORK", 200*time.Millisecond), pause("FLUSH", 20*time.Second))
	case "gate":
		log.Fatal(http.ListenAndServe(":8080", newGate(env("STORES", "store.shop.svc.cluster.local:8080"), number("NEED", 2))))
	case "feed":
		feed(env("GATE", "http://gate.shop.svc.cluster.local:8080"), pause("EVERY", 200*time.Millisecond), number("MOST", 80), number("BYTES", 2<<20))
	default:
		log.Fatalf("unknown part %q", os.Args[1])
	}
}

// user visits the shop once a second, never reuses a connection or an address, and waits one second at most.
func user(address string) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		log.Fatal(err)
	}
	for now := range time.Tick(time.Second) {
		go func() {
			result := visit(host, port)
			fmt.Println(now.Unix(), result, time.Since(now).Round(time.Millisecond))
		}()
	}
}

func visit(host, port string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupHost(ctx, host)
	if err != nil {
		return "FAIL name lookup"
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "http://"+net.JoinHostPort(ips[0], port), nil)
	if err != nil {
		return "FAIL request"
	}
	res, err := (&http.Transport{DisableKeepAlives: true}).RoundTrip(req)
	if err != nil {
		return "FAIL connection"
	}
	defer res.Body.Close()
	if _, err := io.Copy(io.Discard, res.Body); err != nil || res.StatusCode != http.StatusOK {
		return "FAIL answer"
	}
	return "ok"
}

// agents stands for many machines that each ask the API server for the same list.
func agents(machines int, every time.Duration, path string) {
	var ok, failed atomic.Int64
	for i := range machines {
		go func() {
			c := api()
			time.Sleep(every * time.Duration(i) / time.Duration(machines))
			for {
				if code, err := c.do("GET", path, "", nil); err == nil && code == http.StatusOK {
					ok.Add(1)
				} else {
					failed.Add(1)
				}
				time.Sleep(every)
			}
		}()
	}
	for range time.Tick(10 * time.Second) {
		log.Printf("collected %d times, %d errors", ok.Swap(0), failed.Swap(0))
	}
}

// fill leaves behind the events of a busy day.
func fill(namespace string, events, size int) {
	path := "/api/v1/namespaces/" + namespace + "/events"
	message := strings.Repeat("x", size)
	next := make(chan int)
	var failed atomic.Int64
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			c := api()
			for i := range next {
				event := fmt.Sprintf(`{"metadata":{"name":"report-%05d"},"involvedObject":{"kind":"Pod","namespace":%q,"name":"report-%05d"},"type":"Normal","reason":"Finished","message":%q}`, i, namespace, i, message)
				code, err := c.do("POST", path, "application/json", []byte(event))
				if err != nil || (code != http.StatusCreated && code != http.StatusConflict) {
					failed.Add(1)
				}
			}
		})
	}
	for i := range events {
		next <- i
	}
	close(next)
	wg.Wait()
	if n := failed.Load(); n > 0 {
		log.Fatalf("%d of %d events failed", n, events)
	}
	log.Printf("%d events", events)
}

type client struct {
	base, token string
	http        *http.Client
}

func api() client {
	token, err := os.ReadFile(account + "token")
	if err != nil {
		log.Fatal(err)
	}
	ca, err := os.ReadFile(account + "ca.crt")
	if err != nil {
		log.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(ca)
	return client{
		base:  "https://" + net.JoinHostPort(os.Getenv("KUBERNETES_SERVICE_HOST"), os.Getenv("KUBERNETES_SERVICE_PORT")),
		token: string(token),
		http:  &http.Client{Timeout: time.Minute, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}},
	}
}

func (c client) do(method, path, contentType string, body []byte) (int, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	_, err = io.Copy(io.Discard, res.Body)
	return res.StatusCode, err
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func number(name string, fallback int) int {
	n, err := strconv.Atoi(env(name, strconv.Itoa(fallback)))
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return n
}

func pause(name string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(env(name, fallback.String()))
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return d
}
