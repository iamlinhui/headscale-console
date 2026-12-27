package configstore

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnconfiguredDNSHasSpecificError(t *testing.T) {
	s, e := New(Options{})
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/config/dns", nil), "admin")
	if w.Code != 503 || !strings.Contains(w.Body.String(), "configuration_not_configured") {
		t.Fatal(w.Body.String())
	}
}

func TestDecodeAcceptsCharsetAndRejectsTrailingJSON(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	r := httptest.NewRequest("POST", "/api/config/dns/preview", strings.NewReader(`{"name":"ok"}`))
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	w := httptest.NewRecorder()
	if !decode(w, r, &dst) || dst.Name != "ok" {
		t.Fatalf("expected charset header to be accepted, got %d %s", w.Code, w.Body.String())
	}

	r = httptest.NewRequest("POST", "/api/config/dns/preview", strings.NewReader(`{"name":"ok"} {}`))
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	if decode(w, r, &dst) || w.Code != 400 {
		t.Fatalf("expected trailing JSON to be rejected with 400, got %d", w.Code)
	}
}
