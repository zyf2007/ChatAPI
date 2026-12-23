package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zyf2007/ChatAPI/internal/config"
)

func TestCORSPreflightAllowsClientHeadersForConfiguredOrigins(t *testing.T) {
	handler := New(Deps{Config: config.Config{CORSOrigins: []string{"https://chat.example.com"}}})

	tests := []struct {
		name    string
		origin  string
		headers string
		allowed bool
	}{
		{"custom client header", "https://chat.example.com", "authorization,content-type,path", true},
		{"anthropic client headers", "https://chat.example.com", "anthropic-version,content-type,x-api-key", true},
		{"unconfigured origin", "https://other.example.com", "content-type,path", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodOptions, "/v1/chat/completions", nil)
			request.Header.Set("Origin", test.origin)
			request.Header.Set("Access-Control-Request-Method", http.MethodPost)
			request.Header.Set("Access-Control-Request-Headers", test.headers)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			wantOrigin := ""
			if test.allowed {
				wantOrigin = test.origin
			}
			if got := response.Header().Get("Access-Control-Allow-Origin"); got != wantOrigin {
				t.Fatalf("unexpected allow origin: %q, want %q", got, wantOrigin)
			}
			allowed := strings.ToLower(response.Header().Get("Access-Control-Allow-Headers"))
			for _, header := range strings.Split(test.headers, ",") {
				if strings.Contains(allowed, header) != test.allowed {
					t.Fatalf("unexpected allow headers for %q: %q", header, allowed)
				}
			}
		})
	}
}
