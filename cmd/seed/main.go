package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"

	"business_services/internal/app/repository"
	"business_services/internal/database"
	"business_services/internal/storage"
)

func main() {
	_ = godotenv.Load()

	// ==========================================
	// 1. ЗАГРУЗКА ФАЙЛОВ В MINIO (твой старый код)
	// ==========================================
	st, err := storage.NewStorage(storage.Config{
		Endpoint:  env("MINIO_ENDPOINT", "localhost:9000"),
		AccessKey: env("MINIO_ACCESS_KEY", "admin"),
		SecretKey: env("MINIO_SECRET_KEY", "admin12345"),
		Bucket:    env("MINIO_BUCKET", "metoda-media"),
	})
	if err != nil {
		log.Fatal(err)
	}

	files, _ := filepath.Glob("resources/seed/*")
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil {
			log.Println(err)
			continue
		}

		info, _ := f.Stat()
		ext := strings.ToLower(filepath.Ext(p))
		ct := contentType(ext)
		key := "seed/" + filepath.Base(p)

		if err := st.Upload(context.Background(), key, f, info.Size(), ct); err != nil {
			log.Printf("upload %s: %v", p, err)
		} else {
			log.Printf("загружено: %s", key)
		}
		f.Close()
	}

	// ==========================================
	// 2. СОЗДАНИЕ ТЕСТОВЫХ ЗАПИСЕЙ В БД (новый код)
	// ==========================================
	log.Println("--- Начинаем создание стартовых карточек ---")

	// Подключаемся к PostgreSQL (используем те же данные, что и основной сервер)
	dsn := "host=localhost user=admin password=admin dbname=business_services port=5432 sslmode=disable TimeZone=UTC"
	db, err := database.New(dsn)
	if err != nil {
		log.Fatal("Ошибка подключения к БД в сидере:", err)
	}

	repo := repository.New(db)

	// Список тестовых услуг (ключи совпадают с именами файлов в папке seed)
	// Картинки будут подтягиваться из MinIO, если он доступен, или из resources/seed/
	testServices := []repository.Service{
		{Title: "Электрик", Description: "Ремонт проводки и розеток", Price: 1500, AvgTimeMin: 60, ImageKey: "seed/electrician.jpg", CreatorID: 1, Status: repository.StatusDraft},
		{Title: "Сантехник", Description: "Замена труб и смесителей", Price: 2000, AvgTimeMin: 90, ImageKey: "seed/plumber.jpg", VideoKey: "seed/plumber.mp4", CreatorID: 1, Status: repository.StatusDraft},
		{Title: "Сборка мебели", Description: "Сборка шкафов и столов", Price: 3000, AvgTimeMin: 120, ImageKey: "seed/furniture.jpg", CreatorID: 1, Status: repository.StatusDraft},
		{Title: "Ремонт квартир", Description: "Косметический ремонт под ключ", Price: 5000, AvgTimeMin: 240, ImageKey: "seed/repair.jpg", CreatorID: 1, Status: repository.StatusDraft},
	}

	for _, svc := range testServices {
		// Проверяем, нет ли уже такой услуги, чтобы не дублировать при повторном запуске
		var count int64
		db.Model(&repository.Service{}).Where("title = ?", svc.Title).Count(&count)

		if count == 0 {
			// Создаем черновик
			if err := repo.Create(&svc); err != nil {
				log.Printf("❌ Ошибка создания услуги %s: %v", svc.Title, err)
				continue
			}

			// Сразу публикуем, чтобы они появились в сетке
			if err := repo.Publish(svc.ID, 1); err != nil {
				log.Printf("❌ Ошибка публикации %s: %v", svc.Title, err)
			} else {
				log.Printf("✅ Создана и опубликована услуга: %s (ID: %d)", svc.Title, svc.ID)
			}
		} else {
			log.Printf("⏭ Услуга '%s' уже существует, пропускаем", svc.Title)
		}
	}

	log.Println("--- Создание карточек завершено ---")
}

func contentType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	}
	return "application/octet-stream"
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
