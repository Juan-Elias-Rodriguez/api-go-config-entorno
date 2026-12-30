package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlers(t *testing.T) {
	casos := []struct {
		nombre  string
		handler http.HandlerFunc
		ruta    string
		cuerpo  string
	}{
		{"simple", SimpleHandler, "/", "¡Bienvenido a mi API en Go!"},
		{"health", HealthHandler, "/health", "OK"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c.handler(rec, httptest.NewRequest(http.MethodGet, c.ruta, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("código = %d, se esperaba 200", rec.Code)
			}
			if got := rec.Body.String(); got != c.cuerpo {
				t.Errorf("cuerpo = %q, se esperaba %q", got, c.cuerpo)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
				t.Errorf("Content-Type = %q", ct)
			}
		})
	}
}
