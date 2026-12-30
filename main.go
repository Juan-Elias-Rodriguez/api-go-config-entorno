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

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: mux}
	fmt.Printf("Servidor escuchando en http://localhost:%s...\n", cfg.Port)

	if err := serve(srv); err != nil {
		log.Fatalf("el servidor se detuvo por un error: %v", err)
	}
}

// serve arranca el servidor y bloquea hasta que se detiene.
// http.ErrServerClosed es un cierre ordenado (Shutdown/Close), no una falla,
// por eso no se devuelve como error.
func serve(srv *http.Server) error {
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
