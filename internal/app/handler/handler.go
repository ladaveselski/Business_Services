package handler

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"business_services/internal/app/repository"
	"business_services/internal/storage"
)

type Handler struct {
	Repository *repository.Repository
	Storage    *storage.Storage
}

func NewHandler(r *repository.Repository, s *storage.Storage) *Handler {
	return &Handler{Repository: r, Storage: s}
}

// =====================================================================
// HTML-страницы
// =====================================================================

// GET /business_services_feed
// GET /business_services_feed/:id?next=true
func (h *Handler) Feed(ctx *gin.Context) {
	idStr := ctx.Param("id")
	next := ctx.Query("next") == "true"

	var svc repository.BusinessServicesOrder // ← если в lab2 модель Service — замени
	var err error

	if idStr == "" {
		orders, e := h.Repository.GetPublished()
		if e != nil || len(orders) == 0 {
			ctx.Status(http.StatusNotFound)
			return
		}
		svc = orders[0]
	} else {
		id, e := strconv.Atoi(idStr)
		if e != nil {
			ctx.Status(http.StatusBadRequest)
			return
		}
		if next {
			svc, err = h.Repository.GetNextPublished(id)
		} else {
			svc, err = h.Repository.GetPublishedByID(id)
		}
		if err != nil {
			logrus.WithError(err).Warn("лента: услуга не найдена")
			ctx.Status(http.StatusNotFound)
			return
		}
	}

	ctx.HTML(http.StatusOK, "business_services_feed.html", gin.H{
		"title":     svc.Title,
		"active":    "feed",
		"order":     svc,
		"likes":     svc.LikesCount(),
		"image_url": svc.ImageURL(),
		"video_url": svc.VideoURL(),
		"avg_time":  svc.AvgTimeStr(), // ← если в lab2 Deadline — используй svc.DeadlineStr()
	})
}

// GET /business_services_add
func (h *Handler) AddPage(ctx *gin.Context) {
	// В новом визарде черновик не используется — форма пустая
	ctx.HTML(http.StatusOK, "business_services_add.html", gin.H{
		"title":     "Новая заявка",
		"active":    "add",
		"order":     repository.BusinessServicesOrder{},
		"image_url": "/static/seed/plumber.jpg",
		"video_url": "/static/seed/plumber.mp4",
	})
}

// GET /business_services_grid?min=&max=
func (h *Handler) Grid(ctx *gin.Context) {
	minStr := ctx.Query("min")
	maxStr := ctx.Query("max")
	min, _ := strconv.Atoi(minStr)
	max, _ := strconv.Atoi(maxStr)

	orders, err := h.Repository.GetPublishedFiltered(min, max)
	if err != nil {
		logrus.WithError(err).Error("плитка: ошибка выборки")
	}

	type GridCard struct {
		repository.BusinessServicesOrder
		Likes int
	}
	cards := make([]GridCard, 0, len(orders))
	for _, o := range orders {
		cards = append(cards, GridCard{BusinessServicesOrder: o, Likes: o.LikesCount()})
	}

	ctx.HTML(http.StatusOK, "business_services_grid.html", gin.H{
		"title":  "Все заявки",
		"active": "grid",
		"cards":  cards,
		"min":    minStr,
		"max":    maxStr,
	})
}

// =====================================================================
// POST /business_services_add — создать и сразу опубликовать
// =====================================================================

func (h *Handler) CreateDraft(ctx *gin.Context) {
	// 1. Текстовые поля (со Шага 2)
	title := ctx.PostForm("title")
	description := ctx.PostForm("description")
	price, _ := strconv.Atoi(ctx.PostForm("price"))
	avgTime, _ := strconv.Atoi(ctx.PostForm("avg_time_min"))

	// 2. Файлы (со Шага 1)
	var imageKey, videoKey string
	if fh, err := ctx.FormFile("image"); err == nil {
		key, err := h.saveUpload(ctx.Request.Context(), fh, "images")
		if err != nil {
			ctx.String(http.StatusBadRequest, "image: %v", err)
			return
		}
		imageKey = key
	}
	if fh, err := ctx.FormFile("video"); err == nil {
		key, err := h.saveUpload(ctx.Request.Context(), fh, "videos")
		if err != nil {
			ctx.String(http.StatusBadRequest, "video: %v", err)
			return
		}
		videoKey = key
	}

	// 3. Создаём услугу в статусе draft
	svc := repository.BusinessServicesOrder{
		Title:       title,
		Description: description,
		Price:       price,
		AvgTimeMin:  avgTime, // ← если в lab2 поле Deadline time.Time — здесь пропусти, а Deadline ставь time.Time{}
		ImageKey:    imageKey,
		VideoKey:    videoKey,
		CreatorID:   1,
		Status:      repository.StatusDraft,
	}

	if err := h.Repository.Create(&svc); err != nil {
		ctx.String(http.StatusInternalServerError, "create: %v", err)
		return
	}

	// 4. Сразу публикуем (пользователь нажал "Опубликовать")
	if err := h.Repository.Publish(svc.ID, 1); err != nil {
		ctx.String(http.StatusInternalServerError, "publish: %v", err)
		return
	}

	// 5. Редирект на ленту
	ctx.Redirect(http.StatusFound, "/business_services_feed")
}

// =====================================================================
// POST /business_services_publish — публикация по ID
// =====================================================================

func (h *Handler) Publish(ctx *gin.Context) {
	idStr := ctx.PostForm("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.String(http.StatusBadRequest, "некорректный id")
		return
	}
	if err := h.Repository.Publish(id, 1); err != nil {
		logrus.WithError(err).Error("publish")
		ctx.Status(http.StatusInternalServerError)
		return
	}
	ctx.Redirect(http.StatusFound, "/business_services_feed")
}

// =====================================================================
// POST /business_services_delete — soft delete
// =====================================================================

func (h *Handler) Delete(ctx *gin.Context) {
	idStr := ctx.PostForm("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.String(http.StatusBadRequest, "некорректный id")
		return
	}
	if err := h.Repository.SoftDelete(id, 1); err != nil {
		logrus.WithError(err).Error("delete")
		ctx.Status(http.StatusInternalServerError)
		return
	}
	ctx.Redirect(http.StatusFound, "/business_services_grid")
}

// =====================================================================
// Media (MinIO + fallback)
// =====================================================================

func (h *Handler) Media(ctx *gin.Context) {
	key := strings.TrimPrefix(ctx.Param("key"), "/")
	if key == "" {
		ctx.Status(http.StatusNotFound)
		return
	}
	if h.Storage.IsAvailable() {
		h.mediaFromMinIO(ctx, key)
		return
	}
	h.mediaFromLocal(ctx, key)
}

func (h *Handler) mediaFromMinIO(ctx *gin.Context, key string) {
	bg := ctx.Request.Context()
	info, err := h.Storage.Stat(bg, key)
	if err != nil {
		logrus.WithError(err).WithField("key", key).Warn("media: not in MinIO, fallback")
		h.mediaFromLocal(ctx, key)
		return
	}
	obj, err := h.Storage.Get(bg, key)
	if err != nil {
		logrus.WithError(err).Error("media: get from MinIO, fallback")
		h.mediaFromLocal(ctx, key)
		return
	}
	defer obj.Close()

	ctx.Header("Content-Type", info.ContentType)
	ctx.Header("Content-Length", strconv.FormatInt(info.Size, 10))
	ctx.Header("Cache-Control", "public, max-age=86400")
	if info.ETag != "" {
		ctx.Header("ETag", info.ETag)
	}
	ctx.Status(http.StatusOK)
	if _, err := io.Copy(ctx.Writer, obj); err != nil {
		logrus.WithError(err).Error("media: stream MinIO")
	}
}

func (h *Handler) mediaFromLocal(ctx *gin.Context, key string) {
	name := filepath.Base(key)
	if name == "" || name == "." || name == "/" {
		ctx.Status(http.StatusNotFound)
		return
	}
	localPath := filepath.Join("resources", "seed", name)
	info, err := os.Stat(localPath)
	if err != nil || info.IsDir() {
		logrus.WithError(err).WithField("path", localPath).Warn("media: not found locally")
		ctx.Status(http.StatusNotFound)
		return
	}
	f, err := os.Open(localPath)
	if err != nil {
		logrus.WithError(err).Error("media: open local")
		ctx.Status(http.StatusInternalServerError)
		return
	}
	defer f.Close()

	ctx.Header("Content-Type", contentTypeByExt(filepath.Ext(name)))
	ctx.Header("Content-Length", strconv.FormatInt(info.Size(), 10))
	ctx.Header("Cache-Control", "public, max-age=3600")
	ctx.Status(http.StatusOK)
	if _, err := io.Copy(ctx.Writer, f); err != nil {
		logrus.WithError(err).Error("media: stream local")
	}
}

func contentTypeByExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	}
	return "application/octet-stream"
}

// =====================================================================
// Загрузка файлов (UUID + латиница)
// =====================================================================

func (h *Handler) saveUpload(ctx context.Context, fh *multipart.FileHeader, prefix string) (string, error) {
	if fh == nil {
		return "", nil
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	key := prefix + "/" + uuid.NewString() + ext

	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	if !h.Storage.IsAvailable() {
		return key, h.saveLocal(key, f)
	}

	contentType := fh.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return key, h.Storage.Upload(ctx, key, f, fh.Size, contentType)
}

func (h *Handler) saveLocal(key string, r io.Reader) error {
	dir := filepath.Join("resources", "seed")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(dir, filepath.Base(key))
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}
