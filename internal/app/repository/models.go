package repository

import (
	"fmt"
	"time"
)

// User — пользователь приложения.
type User struct {
	ID        uint      `gorm:"primaryKey"`
	Username  string    `gorm:"size:64;uniqueIndex;not null"`
	Email     string    `gorm:"size:128;uniqueIndex;not null"`
	CreatedAt time.Time `gorm:"not null"`
	Likes     []Like    `gorm:"foreignKey:UserID"`
}

func (User) TableName() string { return "users" }

// ProductCategory — карточка товара (услуга).
type ProductCategory struct {
	ID          uint      `gorm:"primaryKey"`
	Title       string    `gorm:"size:128;not null"`
	Description string    `gorm:"type:text"`
	Status      string    `gorm:"size:16;not null;default:draft;check:status IN ('draft','published','deleted')"`
	ImageURL    string    `gorm:"size:512"`
	VideoURL    string    `gorm:"size:512"`
	Price       float64   `gorm:"type:numeric(10,2);not null;default:0"`
	Category    string    `gorm:"size:64;not null;default:''"`
	CreatorID   uint      `gorm:"not null;index"`
	Creator     User      `gorm:"foreignKey:CreatorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt   time.Time `gorm:"not null"`
	PublishedAt *time.Time
	Likes       []Like `gorm:"foreignKey:ProductCategoryID"`
}

func (ProductCategory) TableName() string { return "product_categories" }

// Like — связь м-м пользователей и карточек.
type Like struct {
	ID                uint            `gorm:"primaryKey"`
	UserID            uint            `gorm:"not null;uniqueIndex:ux_likes_user_pc"`
	ProductCategoryID uint            `gorm:"not null;uniqueIndex:ux_likes_user_pc"`
	CreatedAt         time.Time       `gorm:"not null"`
	User              User            `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	ProductCategory   ProductCategory `gorm:"foreignKey:ProductCategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

func (Like) TableName() string { return "likes" }

// ===== Хелперы для шаблонов и DTO =====

func (p ProductCategory) PriceStr() string {
	return fmt.Sprintf("%.0f ₽", p.Price)
}

func (p ProductCategory) CategoryStr() string {
	if p.Category == "" {
		return "—"
	}
	return p.Category
}

func (p ProductCategory) LikesCount() int {
	return len(p.Likes)
}

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusDeleted   = "deleted"
)
