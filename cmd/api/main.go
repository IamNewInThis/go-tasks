package main

import (
	"hola-go/internal/config"
	"hola-go/internal/db"
	"hola-go/internal/server"
	tasks "hola-go/internal/task"
	"log"
)

func main() {
	// Cargar configuración
	cfg := config.Load()

	// Configuración de la base de datos
	dsn := cfg.DB_DSN
	database, err := db.New(dsn)
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer database.Close()

	// Repository
	repo := tasks.NewRepository(database.Conn)

	// Handler
	taskHandler := tasks.NewHandler(repo)

	// Configuración del servidor
	srv := server.New(taskHandler)
	if err := srv.Start("8080"); err != nil {
		log.Fatal(err)
	}
}
