package api

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"business_services/internal/app/handler"
	"business_services/internal/app/repository"
	"business_services/internal/storage"
)

func StartServer(db *gorm.DB) {
	log.Println("Starting server")

	st, err := storage.NewStorage(storage.Config{
		Endpoint:  env("MINIO_ENDPOINT", "localhost:9000"),
		AccessKey: env("MINIO_ACCESS_KEY", "admin"),
		SecretKey: env("MINIO_SECRET_KEY", "admin12345"),
		Bucket:    env("MINIO_BUCKET", "metoda-media"),
		UseSSL:    env("MINIO_USE_SSL", "false") == "true",
	})
	if err != nil {
		logrus.WithError(err).Error("Storage")
	}
	if st.IsAvailable() {
		log.Println("Режим MinIO: включён")
	} else {
		log.Println("Режим: локальные файлы (resources/seed/)")
	}

	repo := repository.New(db)
	h := handler.NewHandler(repo, st)

	r := gin.Default()
	r.LoadHTMLFiles(
		"templates/partials/head.html",
		"templates/partials/bottom_nav.html",
		"templates/partials/like_icon.html",
		"templates/business_services_feed.html",
		"templates/business_services_add.html",
		"templates/business_services_grid.html",
	)
	r.Static("/static", "./resources")

	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/business_services_feed")
	})
	r.GET("/business_services_feed", h.Feed)
	r.GET("/business_services_feed/:id", h.Feed)
	r.GET("/business_services_add", h.AddPage)
	r.GET("/business_services_grid", h.Grid)
	r.POST("/business_services_add", h.CreateDraft)
	r.POST("/business_services_publish", h.Publish)
	r.POST("/business_services_delete", h.Delete)
	r.GET("/business_services_media/*key", h.Media)

	log.Println("Сервер слушает :8081")
	if err := r.Run(":8081"); err != nil {
		logrus.WithError(err).Fatal("сервер упал")
	}
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
