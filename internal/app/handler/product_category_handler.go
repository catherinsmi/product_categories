package handler

import (
	"net/http"
	"strconv"

	"product_categories/internal/app/repository"
	"product_categories/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ProductCategoryHandler struct {
	repo *repository.Repo
	st   *storage.Storage
	log  *logrus.Logger
}

func NewProductCategoryHandler(repo *repository.Repo, st *storage.Storage, log *logrus.Logger) *ProductCategoryHandler {
	return &ProductCategoryHandler{repo: repo, st: st, log: log}
}

// GET /api/product_categories
func (h *ProductCategoryHandler) GetList(c *gin.Context) {
	min, _ := strconv.ParseFloat(c.Query("min"), 64)
	max, _ := strconv.ParseFloat(c.Query("max"), 64)

	list, err := h.repo.Grid(min, max)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
		return
	}

	currentID := CurrentUserID()
	result := make([]ProductCategoryListResponse, 0, len(list))
	for _, p := range list {
		result = append(result, ProductCategoryListResponse{
			ID:         p.ID,
			Title:      p.Title,
			Price:      p.Price,
			Category:   p.Category,
			ImageURL:   h.getMediaURL(p.ImageURL),
			IsOwner:    p.CreatorID == currentID,
			LikesCount: p.LikesCount(),
		})
	}
	c.JSON(http.StatusOK, result)
}

// GET /api/product_categories/feed
func (h *ProductCategoryHandler) GetFeed(c *gin.Context) {
	idStr := c.Query("id")
	next := c.Query("next") == "true"

	var id uint
	if idStr != "" {
		parsed, _ := strconv.ParseUint(idStr, 10, 64)
		id = uint(parsed)
	}

	var p *repository.ProductCategory
	var err error
	if id == 0 {
		p, err = h.repo.FeedFirst()
	} else {
		p, err = h.repo.FeedByID(id, next)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, h.toFeedResponse(*p))
}

// GET /api/product_categories/draft
func (h *ProductCategoryHandler) GetDraft(c *gin.Context) {
	draft, err := h.repo.DraftByCreator(CurrentUserID())
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "draft not found"})
		return
	}

	c.JSON(http.StatusOK, DraftResponse{
		ID:          draft.ID,
		Title:       draft.Title,
		Description: draft.Description,
		Price:       draft.Price,
		Category:    draft.Category,
		ImageURL:    h.getMediaURL(draft.ImageURL),
		VideoURL:    h.getMediaURL(draft.VideoURL),
		CreatedAt:   draft.CreatedAt,
	})
}

// POST /api/product_categories
// ШАГ 1: Принимает только название, картинку и видео. Создает черновик.
func (h *ProductCategoryHandler) Create(c *gin.Context) {
	title := c.PostForm("title")

	var imgKey, vidKey string
	if img, err := c.FormFile("image"); err == nil {
		imgKey, _ = h.st.UploadFile(img)
	}
	if vid, err := c.FormFile("video"); err == nil {
		vidKey, _ = h.st.UploadFile(vid)
	}

	p := &repository.ProductCategory{
		Title:     title,
		ImageURL:  imgKey,
		VideoURL:  vidKey,
		CreatorID: CurrentUserID(),
		// Description, Price, Category остаются пустыми (заполним на шаге 2)
	}

	if err := h.repo.CreateDraft(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": p.ID})
}

// PUT /api/product_categories/:id/publish
// ШАГ 2: Принимает описание, цену, категорию. Обновляет черновик и публикует.
func (h *ProductCategoryHandler) Publish(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	desc := c.PostForm("description")
	priceStr := c.PostForm("price")
	category := c.PostForm("category")
	price, _ := strconv.ParseFloat(priceStr, 64)

	if err := h.repo.UpdateDraftAndPublish(uint(id), CurrentUserID(), desc, price, category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot publish: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "published"})
}

// DELETE /api/product_categories/:id
func (h *ProductCategoryHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	if err := h.repo.DeleteProductCategory(uint(id), CurrentUserID()); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "cannot delete: not your item or not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// POST /api/product_categories/:id/like
func (h *ProductCategoryHandler) Like(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req struct {
		Like int `json:"like"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	if req.Like == 1 {
		h.repo.AddLike(CurrentUserID(), uint(id))
	} else {
		h.repo.RemoveLike(CurrentUserID(), uint(id))
	}
	c.JSON(http.StatusOK, gin.H{"message": "success"})
}
