package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validCase = `{
  "liquid": {"name": "water"},
  "diameter": 0.5,
  "pressure_drop": 2.0,
  "unit": "mm-bar"
}`

func TestHealth(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health code %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health body %q", rec.Body.String())
	}
}

func TestD32Endpoint(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/d32", strings.NewReader(validCase))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("d32 code %d body %s", rec.Code, rec.Body.String())
	}
	var resp d32Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.D32M <= 0 || resp.D32M > 1e-3 {
		t.Fatalf("d32_m must be in the micron-to-sub-mm range, got %v", resp.D32M)
	}
	if resp.Weber <= 0 {
		t.Fatalf("weber must be positive, got %v", resp.Weber)
	}
	if resp.Cd != 1 {
		t.Fatalf("default Cd must be 1, got %v", resp.Cd)
	}
}

func TestD32IllegalPressure(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{
	  "liquid": {"name": "water"},
	  "diameter": 0.5,
	  "pressure_drop": 0,
	  "unit": "mm-bar"
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/d32", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "error") {
		t.Fatalf("body should contain error: %q", rec.Body.String())
	}
}

func TestD32InvalidJSON(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/d32", strings.NewReader(`{bad`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestD32MethodNotAllowed(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/d32", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestVerifyEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/verify", strings.NewReader(validCase))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("verify code %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "pressure_4x_velocity") {
		t.Fatalf("expected pressure_4x_velocity in body, got %s", rec.Body.String())
	}
}

func TestVerifyIllegalDiameter(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{
	  "liquid": {"name": "water"},
	  "diameter": 0,
	  "pressure_drop": 2.0,
	  "unit": "mm-bar"
	}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/verify", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}
