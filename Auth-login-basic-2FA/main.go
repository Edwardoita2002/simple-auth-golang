package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"

	"auth-go/internal/api"
	"auth-go/internal/store"
)

func main() {
	connStr := "port=5432 user=postgres dbname=login-golan password=Hola1133. sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Error conectando a la BD: %v", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	log.Println("✅ Conexión a base de datos exitosa")

	storage := store.NewPostgresStorage(db)

	server := api.NewAPIServer(":8088", storage)

	log.Println("🚀 Servidor escuchando en http://localhost:8080")
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
