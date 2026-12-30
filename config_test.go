package main

import "testing"

func TestLoadConfigFaltaDBURL(t *testing.T) {
	t.Setenv("DB_URL", "")
	t.Setenv("PORT", "9000")

	cfg, err := LoadConfig()
	if err == nil {
		t.Fatalf("se esperaba un error sin DB_URL, se obtuvo %+v", cfg)
	}
}

func TestLoadConfigPuertoPorDefecto(t *testing.T) {
	t.Setenv("DB_URL", "postgres://ejemplo")
	t.Setenv("PORT", "")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, se esperaba 8080", cfg.Port)
	}
}

func TestLoadConfigPuertoDinamico(t *testing.T) {
	t.Setenv("DB_URL", "postgres://ejemplo")
	t.Setenv("PORT", "9090")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cfg.Port != "9090" || cfg.DatabaseURL != "postgres://ejemplo" {
		t.Errorf("config incorrecta: %+v", cfg)
	}
}

func TestLoadConfigPuertoInvalido(t *testing.T) {
	for _, p := range []string{"abc", "0", "70000", "-5"} {
		t.Run(p, func(t *testing.T) {
			t.Setenv("DB_URL", "postgres://ejemplo")
			t.Setenv("PORT", p)
			if _, err := LoadConfig(); err == nil {
				t.Errorf("PORT=%q debería dar error", p)
			}
		})
	}
}
