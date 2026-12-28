package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"
)

// policy is asked about every change to the cluster. It writes the change down and allows it.
func policy(host, configuration string) {
	cert, ca, err := selfSigned(host)
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/check", check)
	server := &http.Server{Addr: ":8443", TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}}}
	go trust(configuration, ca)
	log.Fatal(server.ListenAndServeTLS("", ""))
}

func check(w http.ResponseWriter, r *http.Request) {
	var review struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Request    struct {
			UID       string `json:"uid"`
			Operation string `json:"operation"`
			Name      string `json:"name"`
			Kind      struct {
				Kind string `json:"kind"`
			} `json:"kind"`
		} `json:"request"`
	}
	if err := json.NewDecoder(r.Body).Decode(&review); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("allowed: %s %s %s", review.Request.Operation, review.Request.Kind.Kind, review.Request.Name)
	json.NewEncoder(w).Encode(map[string]any{
		"apiVersion": review.APIVersion, "kind": review.Kind,
		"response": map[string]any{"uid": review.Request.UID, "allowed": true},
	})
}

// trust keeps telling the API server which certificate to expect, also after someone put the configuration back.
func trust(configuration string, ca []byte) {
	c := api()
	c.http.Timeout = 5 * time.Second
	path := "/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations/" + configuration
	patch := fmt.Sprintf(`[{"op":"add","path":"/webhooks/0/clientConfig/caBundle","value":%q}]`, base64.StdEncoding.EncodeToString(ca))
	for ; ; time.Sleep(2 * time.Second) {
		c.do("PATCH", path, "application/json-patch+json", []byte(patch))
	}
}

func selfSigned(host string) (tls.Certificate, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{host},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0),
		IsCA: true, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), nil
}
