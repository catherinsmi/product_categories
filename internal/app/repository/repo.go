package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// ============================================================
// Чтение (GET)
// ============================================================

func (r *Repo) FeedByID(id uint, next bool) (*ProductCategory, error) {
	var p ProductCategory

	if next {
		err := r.db.Preload("Likes").
			Where("status = ? AND id > ?", StatusPublished, id).
			Order("id ASC").
			First(&p).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = r.db.Preload("Likes").
				Where("status = ?", StatusPublished).
				Order("id ASC").
				First(&p).Error
		}

		if err != nil {
			return nil, err
		}
		return &p, nil
	}

	err := r.db.Preload("Likes").
		Where("id = ? AND status = ?", id, StatusPublished).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) FeedFirst() (*ProductCategory, error) {
	var p ProductCategory
	err := r.db.Preload("Likes").
		Where("status = ?", StatusPublished).
		Order("id ASC").
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) DraftByCreator(creatorID uint) (*ProductCategory, error) {
	var p ProductCategory
	err := r.db.Preload("Likes").
		Where("creator_id = ? AND status = ?", creatorID, StatusDraft).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) Grid(min, max float64) ([]ProductCategory, error) {
	q := r.db.Preload("Likes").Where("status = ?", StatusPublished)

	if min > 0 {
		q = q.Where("price >= ?", min)
	}
	if max > 0 {
		q = q.Where("price <= ?", max)
	}

	var list []ProductCategory
	err := q.Order("id ASC").Find(&list).Error
	return list, err
}

// ============================================================
// Изменение (POST/PUT/DELETE)
// ============================================================

// CreateDraft — создает новую карточку в статусе черновика (только название и медиа).
func (r *Repo) CreateDraft(p *ProductCategory) error {
	p.Status = StatusDraft
	p.CreatedAt = time.Now()
	return r.db.Create(p).Error
}

// UpdateDraftAndPublish — обновляет поля черновика (описание, цена, категория)
// и сразу меняет статус на 'published'. Разрешено только владельцу.
func (r *Repo) UpdateDraftAndPublish(id, creatorID uint, desc string, price float64, category string) error {
	now := time.Now()
	res := r.db.Model(&ProductCategory{}).
		Where("id = ? AND creator_id = ? AND status = ?", id, creatorID, StatusDraft).
		Updates(map[string]interface{}{
			"description":  desc,
			"price":        price,
			"category":     category,
			"status":       StatusPublished,
			"published_at": &now,
		})

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("draft not found or you are not the owner")
	}
	return nil
}

// DeleteProductCategory — мягкое удаление через ORM (только для владельца, только published).
func (r *Repo) DeleteProductCategory(id, creatorID uint) error {
	res := r.db.Model(&ProductCategory{}).
		Where("id = ? AND creator_id = ? AND status = ?", id, creatorID, StatusPublished).
		Update("status", StatusDeleted)

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("record not found or you are not the owner")
	}
	return nil
}

// ============================================================
// Лайки и Пользователи
// ============================================================

func (r *Repo) AddLike(userID, productCategoryID uint) error {
	like := &Like{
		UserID:            userID,
		ProductCategoryID: productCategoryID,
		CreatedAt:         time.Now(),
	}
	return r.db.Where("user_id = ? AND product_category_id = ?", userID, productCategoryID).
		FirstOrCreate(like).Error
}

func (r *Repo) RemoveLike(userID, productCategoryID uint) error {
	return r.db.Where("user_id = ? AND product_category_id = ?", userID, productCategoryID).
		Delete(&Like{}).Error
}

func (r *Repo) CreateUser(user *User) error {
	return r.db.Create(user).Error
}
