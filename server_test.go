package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

// Un cierre ordenado (Shutdown) no debe considerarse un error.
func TestServeCierreOrdenado(t *testing.T) {
	srv := &http.Server{Addr: "127.0.0.1:0"}
	resultado := make(chan error, 1)
	go func() { resultado <- serve(srv) }()

	time.Sleep(50 * time.Millisecond) // deja que el servidor arranque
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown falló: %v", err)
	}

	select {
	case err := <-resultado:
		if err != nil {
			t.Errorf("serve devolvió %v tras un cierre ordenado, se esperaba nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("serve no volvió después del Shutdown")
	}
}

// Un puerto ocupado sí es un error real y debe propagarse.
func TestServePuertoOcupado(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	srv := &http.Server{Addr: ln.Addr().String()}
	if err := serve(srv); err == nil {
		t.Error("se esperaba un error con el puerto ocupado")
	}
}
