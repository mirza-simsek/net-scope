package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func withMyIPProviders(t *testing.T, providers []string) {
	t.Helper()
	original := myIPProviders
	myIPProviders = providers
	t.Cleanup(func() { myIPProviders = original })
}

func TestMyIPServiceLookupSaglayicidanIPAlir(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("203.0.113.42\n"))
	}))
	defer server.Close()

	withMyIPProviders(t, []string{server.URL})
	svc := NewMyIPService(2 * time.Second)

	result, err := svc.Lookup(context.Background())
	if err != nil {
		t.Fatalf("Lookup() hata döndürdü: %v", err)
	}
	if result.IP != "203.0.113.42" {
		t.Fatalf("Lookup() IP = %q, want %q", result.IP, "203.0.113.42")
	}
}

func TestMyIPServiceLookupIlkSaglayiciBasarisizOlursaDigerineGecer(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()

	working := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("198.51.100.7"))
	}))
	defer working.Close()

	withMyIPProviders(t, []string{failing.URL, working.URL})
	svc := NewMyIPService(2 * time.Second)

	result, err := svc.Lookup(context.Background())
	if err != nil {
		t.Fatalf("Lookup() hata döndürdü: %v", err)
	}
	if result.IP != "198.51.100.7" {
		t.Fatalf("Lookup() IP = %q, want %q", result.IP, "198.51.100.7")
	}
}

func TestMyIPServiceLookupTumSaglayicilarBasarisizOlursaHataDoner(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()

	withMyIPProviders(t, []string{failing.URL})
	svc := NewMyIPService(2 * time.Second)

	if _, err := svc.Lookup(context.Background()); err == nil {
		t.Fatal("Lookup() tüm sağlayıcılar başarısız olduğunda hata dönmeliydi")
	}
}
