package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeJSON(recorder, http.StatusOK, map[string]string{"status": "ok"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var payload map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("payload status = %q", payload["status"])
	}
}

func TestParsePaginationDefaults(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/clubs", nil)
	limit, offset, err := parsePagination(request)
	if err != nil {
		t.Fatal(err)
	}
	if limit != 20 || offset != 0 {
		t.Fatalf("pagination = (%d, %d), want (20, 0)", limit, offset)
	}
}

func TestParsePaginationValidValues(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/clubs?limit=50&offset=100", nil)
	limit, offset, err := parsePagination(request)
	if err != nil {
		t.Fatal(err)
	}
	if limit != 50 || offset != 100 {
		t.Fatalf("pagination = (%d, %d), want (50, 100)", limit, offset)
	}
}

func TestParsePaginationRejectsInvalidValues(t *testing.T) {
	tests := []string{
		"/api/v1/clubs?limit=0",
		"/api/v1/clubs?limit=101",
		"/api/v1/clubs?limit=abc",
		"/api/v1/clubs?offset=-1",
		"/api/v1/clubs?offset=abc",
	}
	for _, target := range tests {
		t.Run(target, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, target, nil)
			if _, _, err := parsePagination(request); err == nil {
				t.Fatalf("parsePagination(%q) expected an error", target)
			}
		})
	}
}

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	handler := cors(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), "https://desportoalbicastrense.pt, http://localhost:5173")

	request := httptest.NewRequest(http.MethodGet, "/api/v1", nil)
	request.Header.Set("Origin", "https://desportoalbicastrense.pt")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "https://desportoalbicastrense.pt" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want configured origin", got)
	}
	if got := recorder.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("Vary = %q, want Origin", got)
	}
}

func TestCORSRejectsUnconfiguredOrigin(t *testing.T) {
	handler := cors(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), "https://desportoalbicastrense.pt")

	request := httptest.NewRequest(http.MethodGet, "/api/v1", nil)
	request.Header.Set("Origin", "https://example.com")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected Access-Control-Allow-Origin: %q", got)
	}
}

func TestCORSPreflight(t *testing.T) {
	handler := cors(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("preflight request must not reach the application handler")
	}), "http://localhost:5173")

	request := httptest.NewRequest(http.MethodOptions, "/api/v1", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("expected CORS methods header")
	}
}

func TestPasswordHashRoundTrip(t *testing.T) {
	password := "uma-palavra-passe-forte-2026"
	encoded := hashPassword(password)
	if !verifyPassword(password, encoded) {
		t.Fatal("password hash should validate the original password")
	}
	if verifyPassword("outra-palavra-passe", encoded) {
		t.Fatal("password hash must reject a different password")
	}
}

func TestTokenHashIsDeterministicAndOpaque(t *testing.T) {
	token, storedHash, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < 40 || len(storedHash) != 64 {
		t.Fatalf("unexpected token/hash lengths: %d/%d", len(token), len(storedHash))
	}
	if hashToken(token) != storedHash {
		t.Fatal("stored token hash should match the generated token")
	}
	if storedHash == token {
		t.Fatal("database hash must not contain the raw session token")
	}
}
