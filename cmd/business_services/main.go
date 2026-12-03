package main

import (
	"log"

	"github.com/joho/godotenv"

	"business_services/internal/api"
	"business_services/internal/app/repository"
	"business_services/internal/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("нет .env, используем переменные окружения")
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("PostgreSQL: %v", err)
	}

	// Миграции (если их ещё нет)
	if err := db.AutoMigrate(
		&repository.User{},
		&repository.BusinessServicesOrder{},
		&repository.Like{},
	); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	log.Println("PostgreSQL подключён")

	api.StartServer(db)
}
