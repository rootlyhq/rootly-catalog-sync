package client

import (
	"errors"
	"net/http"
	"testing"

	"github.com/rootlyhq/rootly-catalog-sync/oauth"
)

type refusingTransport struct {
	calls int
}

func (t *refusingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	t.calls++
	return nil, oauth.ErrReadOnlyLogin
}

func TestRetryStopsOnReadOnlyLogin(t *testing.T) {
	transport := &refusingTransport{}
	rc := &retryHTTPClient{inner: &http.Client{Transport: transport}, maxRetries: 1}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://example.invalid", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := rc.Do(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, oauth.ErrReadOnlyLogin) {
		t.Errorf("error = %v, want ErrReadOnlyLogin", err)
	}
	if transport.calls != 1 {
		t.Errorf("calls = %d, want 1", transport.calls)
	}
}
