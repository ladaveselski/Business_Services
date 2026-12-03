package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrNotFound    = errors.New("запись не найдена")
	ErrNotOwner    = errors.New("нет прав на изменение")
	ErrWrongStatus = errors.New("неверный статус для операции")
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ---------- Чтение ----------

func (r *Repository) GetPublished() ([]BusinessServicesOrder, error) {
	var res []BusinessServicesOrder
	err := r.db.
		Preload("Likes").
		Where("status = ?", StatusPublished).
		Order("id ASC").
		Find(&res).Error
	return res, err
}

func (r *Repository) GetPublishedByID(id int) (BusinessServicesOrder, error) {
	var s BusinessServicesOrder
	err := r.db.
		Preload("Likes").
		Where("id = ? AND status = ?", id, StatusPublished).
		First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BusinessServicesOrder{}, ErrNotFound
	}
	return s, err
}

func (r *Repository) GetNextPublished(id int) (BusinessServicesOrder, error) {
	var s BusinessServicesOrder

	// Ищем следующий по ID
	err := r.db.
		Preload("Likes").
		Where("status = ? AND id > ?", StatusPublished, id).
		Order("id ASC").
		First(&s).Error
	if err == nil {
		return s, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return BusinessServicesOrder{}, err
	}

	// Если следующего нет, возвращаем первый
	err = r.db.
		Preload("Likes").
		Where("status = ?", StatusPublished).
		Order("id ASC").
		First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BusinessServicesOrder{}, ErrNotFound
	}
	return s, err
}

func (r *Repository) GetPublishedFiltered(minPrice, maxPrice int) ([]BusinessServicesOrder, error) {
	q := r.db.Preload("Likes").Where("status = ?", StatusPublished)
	if minPrice > 0 {
		q = q.Where("price >= ?", minPrice)
	}
	if maxPrice > 0 {
		q = q.Where("price <= ?", maxPrice)
	}
	var res []BusinessServicesOrder
	err := q.Order("id ASC").Find(&res).Error
	return res, err
}

// GetDraft — если понадобится для старых методов
func (r *Repository) GetDraft(userID int) (BusinessServicesOrder, error) {
	var s BusinessServicesOrder
	err := r.db.
		Preload("Likes").
		Where("creator_id = ? AND status = ?", userID, StatusDraft).
		Order("id DESC").
		First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BusinessServicesOrder{}, ErrNotFound
	}
	return s, err
}

// ---------- Запись ----------

func (r *Repository) Create(s *BusinessServicesOrder) error {
	return r.db.Create(s).Error
}

// Publish — draft -> published
func (r *Repository) Publish(id, userID int) error {
	var s BusinessServicesOrder
	if err := r.db.First(&s, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if s.CreatorID != userID {
		return ErrNotOwner
	}
	if s.Status != StatusDraft {
		return ErrWrongStatus
	}
	now := time.Now()
	return r.db.Model(&s).Updates(map[string]interface{}{
		"status":       StatusPublished,
		"published_at": &now,
	}).Error
}

// SoftDelete — status = deleted, deleted_at = now
func (r *Repository) SoftDelete(id, userID int) error {
	var s BusinessServicesOrder
	if err := r.db.First(&s, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if s.CreatorID != userID {
		return ErrNotOwner
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&s).Update("status", StatusDeleted).Error; err != nil {
			return err
		}
		return tx.Delete(&s).Error
	})
}
