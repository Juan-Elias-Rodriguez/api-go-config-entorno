package main

import (
	"fmt"
	"log"
	"net/http"
)

// SimpleHandler responde con el mensaje de bienvenida de la API.
func SimpleHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "¡Bienvenido a mi API en Go!")
}

// HealthHandler responde "OK" para indicar que el servicio está vivo.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}
