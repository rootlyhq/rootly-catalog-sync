package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestNewHTTPClient_ExplainsWritesRefusedByReadOnlyLogin(t *testing.T) {
	tests := []struct {
		name   string
		scope  string
		method string
		status int
		want   bool
	}{
		{"read-only write hidden as not found", "openid ir.incidents:read", http.MethodPatch, http.StatusNotFound, true},
		{"read-only write forbidden", "openid ir.incidents:read", http.MethodPost, http.StatusForbidden, true},
		{"read-only write accepted", "openid ir.incidents:read", http.MethodPost, http.StatusOK, false},
		{"read-only read not found", "openid ir.incidents:read", http.MethodGet, http.StatusNotFound, false},
		{"write login not found", "openid ir.incidents:write", http.MethodPatch, http.StatusNotFound, false},
		{"login saved before scopes were stored", "", http.MethodPatch, http.StatusNotFound, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			tok := (&oauth2.Token{AccessToken: "a", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)}).
				WithExtra(map[string]any{"scope": tt.scope})
			if err := SaveOAuth2Token(tok); err != nil {
				t.Fatal(err)
			}
			backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer backend.Close()

			for attempt := 1; attempt <= 2; attempt++ {
				client, err := NewHTTPClient(&oauth2.Config{ClientID: "test"}, http.DefaultTransport, "test")
				if err != nil {
					t.Fatal(err)
				}
				req, err := http.NewRequestWithContext(context.Background(), tt.method, backend.URL, http.NoBody)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := client.Do(req)
				if resp != nil {
					_ = resp.Body.Close()
				}
				if got := errors.Is(err, ErrReadOnlyLogin); got != tt.want {
					t.Errorf("attempt %d: read-only error = %v, want %v (err: %v)", attempt, got, tt.want, err)
				}
				if !tt.want && err != nil {
					t.Errorf("attempt %d: unexpected error: %v", attempt, err)
				}
			}
		})
	}
}
