package main

import (
	"log"

	"github.com/joho/godotenv"

	"business_services/internal/api"
	"business_services/internal/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("нет .env, используем переменные окружения")
	}

	dsn := "host=localhost user=admin password=admin dbname=business_services port=5432 sslmode=disable TimeZone=UTC"
	db, err := database.New(dsn)
	if err != nil {
		log.Fatalf("не удалось инициализировать БД: %v", err)
	}

	api.StartServer(db)
}
