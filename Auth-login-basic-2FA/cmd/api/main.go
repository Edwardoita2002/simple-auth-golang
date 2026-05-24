package main

import (
	"auth-go/internal/services"
	"database/sql"
	"log"

	_ "github.com/lib/pq"

	"auth-go/internal/api"
	"auth-go/internal/store"
)

func main() {
	connStr := "port=5432 user=postgres dbname=goauth password=password sslmode=disable"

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

	mailer := services.NewEmailService(
		"sandbox.smtp.mailtrap.io",
		"2525",
		"USER",
		"PASSWORD",
	)

	server := api.NewAPIServer(":8088", storage, mailer)

	log.Println("🚀 Servidor escuchando en http://localhost:8080")
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
