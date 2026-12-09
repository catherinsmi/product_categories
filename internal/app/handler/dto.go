package handler

import (
	"product_categories/internal/app/repository"
	"time"
)

// Синглтон текущего пользователя (требование Л3)
var currentUserID uint = 1

func CurrentUserID() uint {
	return currentUserID
}

type ProductCategoryListResponse struct {
	ID         uint    `json:"id"`
	Title      string  `json:"title"`
	Price      float64 `json:"price"`
	Category   string  `json:"category"`
	ImageURL   string  `json:"image_url"`
	IsOwner    bool    `json:"is_owner"`
	LikesCount int     `json:"likes_count"`
}

type FeedResponse struct {
	ID         uint    `json:"id"`
	Title      string  `json:"title"`
	Price      float64 `json:"price"`
	Category   string  `json:"category"`
	VideoURL   string  `json:"video_url"`
	ImageURL   string  `json:"image_url"`
	IsLiked    bool    `json:"is_liked"`
	LikesCount int     `json:"likes_count"`
}

type DraftResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Category    string    `json:"category"`
	ImageURL    string    `json:"image_url"`
	VideoURL    string    `json:"video_url"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *ProductCategoryHandler) getMediaURL(key string) string {
	if key == "" {
		return ""
	}
	return h.st.GetFileURL(key)
}

func (h *ProductCategoryHandler) toFeedResponse(p repository.ProductCategory) FeedResponse {
	isLiked := false
	currentID := CurrentUserID()
	for _, like := range p.Likes {
		if like.UserID == currentID {
			isLiked = true
			break
		}
	}
	return FeedResponse{
		ID:         p.ID,
		Title:      p.Title,
		Price:      p.Price,
		Category:   p.Category,
		VideoURL:   h.getMediaURL(p.VideoURL),
		ImageURL:   h.getMediaURL(p.ImageURL),
		IsLiked:    isLiked,
		LikesCount: p.LikesCount(),
	}
}

// package handler

// import (
// 	"product_categories/internal/app/repository"
// 	"time"
// )

// // CurrentUserID — заглушка вместо авторизации.
// func CurrentUserID() uint {
// 	return 1
// }

// type ProductCategoryListResponse struct {
// 	ID       uint    `json:"id"`
// 	Title    string  `json:"title"`
// 	Price    float64 `json:"price"`
// 	Category string  `json:"category"`
// 	ImageURL string  `json:"image_url"`
// 	IsOwner  bool    `json:"is_owner"`
// }

// type FeedResponse struct {
// 	ID       uint    `json:"id"`
// 	Title    string  `json:"title"`
// 	Price    float64 `json:"price"`
// 	Category string  `json:"category"`
// 	VideoURL string  `json:"video_url"`
// 	ImageURL string  `json:"image_url"`
// 	IsLiked  bool    `json:"is_liked"`
// }

// type DraftResponse struct {
// 	ID          uint      `json:"id"`
// 	Title       string    `json:"title"`
// 	Description string    `json:"description"`
// 	Price       float64   `json:"price"`
// 	Category    string    `json:"category"`
// 	ImageURL    string    `json:"image_url"`
// 	VideoURL    string    `json:"video_url"`
// 	CreatedAt   time.Time `json:"created_at"`
// }

// func (h *ProductCategoryHandler) getMediaURL(key string) string {
// 	if key == "" {
// 		return ""
// 	}
// 	return h.st.GetFileURL(key)
// }

// func (h *ProductCategoryHandler) toFeedResponse(p repository.ProductCategory) FeedResponse {
// 	isLiked := false
// 	currentID := CurrentUserID()
// 	for _, like := range p.Likes {
// 		if like.UserID == currentID {
// 			isLiked = true
// 			break
// 		}
// 	}
// 	return FeedResponse{
// 		ID:       p.ID,
// 		Title:    p.Title,
// 		Price:    p.Price,
// 		Category: p.Category,
// 		VideoURL: h.getMediaURL(p.VideoURL),
// 		ImageURL: h.getMediaURL(p.ImageURL),
// 		IsLiked:  isLiked,
// 	}
// }
