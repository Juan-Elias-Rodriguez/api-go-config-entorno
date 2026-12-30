package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config agrupa toda la configuración de la API leída del entorno.
type Config struct {
	Port        string
	DatabaseURL string
}

// LoadConfig carga la configuración desde variables de entorno.
//
// Si existe un archivo .env lo usa (desarrollo local). Si no existe no es un
// error fatal: en producción las variables las inyecta el sistema.
// Devuelve un error si falta una variable crítica (DB_URL) o si el puerto
// no es válido.
func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("aviso: no se cargó .env (%v); se usan las variables del sistema", err)
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("la variable DB_URL es obligatoria")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // valor por defecto
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("PORT inválido %q: debe ser un número entre 1 y 65535", port)
	}

	return &Config{Port: port, DatabaseURL: dbURL}, nil
}
