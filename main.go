package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("configuración inválida: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", SimpleHandler)
	mux.HandleFunc("/health", HealthHandler)

	addr := ":" + cfg.Port
	fmt.Printf("Servidor escuchando en http://localhost:%s...\n", cfg.Port)

	// ListenAndServe es bloqueante: solo vuelve si hay un error.
	// http.ErrServerClosed es un cierre ordenado, no una falla.
	if err := http.ListenAndServe(addr, mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("el servidor se detuvo por un error: %v", err)
	}
}
