package trenova_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	trenova "github.com/trenova-app/trenova-go"
)

func TestRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()
	for _, origin := range []string{"", "http://example.com", "https://foo:secret@example.com", "https://example.com/private", "https://example.com/?x=1"} {
		if _, err := trenova.New(trenova.Config{APIKey: "fixture", BaseURL: origin}); err == nil {
			t.Errorf("accepted invalid origin %q", origin)
		}
	}
	if _, err := trenova.New(trenova.Config{BaseURL: "https://example.com"}); err == nil {
		t.Fatal("accepted missing key")
	}
}

func TestRedirectAndCancellation(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/tms/customers/customer" {
			t.Error("followed redirect")
		}
		w.Header().Set("Location", "/other")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	api, err := trenova.New(trenova.Config{BaseURL: server.URL, APIKey: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	var failure *trenova.Error
	_, err = api.Customers.Get(t.Context(), "customer")
	if !errors.As(err, &failure) || failure.Status != http.StatusTemporaryRedirect {
		t.Fatal(err)
	}
	if _, err = api.Customers.Get(t.Context(), ".."); err == nil {
		t.Fatal("accepted unsafe segment")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = api.Customers.Get(ctx, "customer"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRetryKeepsWriteKey(t *testing.T) {
	t.Parallel()
	seen := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Header.Get("Idempotency-Key")
		if len(seen) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	api, err := trenova.New(trenova.Config{BaseURL: server.URL, APIKey: "fixture", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if err = api.Accounts.Delete(t.Context(), "account", "import-1"); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || <-seen != "import-1" || <-seen != "import-1" {
		t.Fatal("expected same key on retry")
	}
}
