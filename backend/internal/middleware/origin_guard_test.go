package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOriginGuardRejectsCrossSiteMutation(t *testing.T) {
	called := false
	handler := OriginGuard("https://processcanvas.vercel.app", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodPost, "/api/processes", nil)
	request.Header.Set("Origin", "https://attacker.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden || called {
		t.Fatalf("expected rejected request, got status=%d called=%v", response.Code, called)
	}
}

func TestOriginGuardAllowsConfiguredAndNonBrowserRequests(t *testing.T) {
	handler := OriginGuard("https://processcanvas.vercel.app/", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, origin := range []string{"https://processcanvas.vercel.app", ""} {
		request := httptest.NewRequest(http.MethodPatch, "/api/processes/1", nil)
		request.Header.Set("Origin", origin)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusNoContent {
			t.Fatalf("origin %q: expected allowed request, got %d", origin, response.Code)
		}
	}
}
