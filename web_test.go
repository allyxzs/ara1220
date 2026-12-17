package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1220"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12200`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndReport(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"onTimePct":57.14`) ||
		!strings.Contains(rec.Body.String(), "D-101") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"deliveries":[{"id":"D-1","zone":"North","status":"delivered","promisedHour":9,"deliveredHour":10,"attempts":2}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/report", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"late":1`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/report", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/report", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET report should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1220") {
		t.Fatal("page")
	}
}
