package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"product_categories/internal/app/handler"
	"product_categories/internal/app/repository"
	"product_categories/internal/storage"
)

func NewServer(repo *repository.Repo, st *storage.Storage, log *logrus.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(loggerMiddleware(log))
	r.Use(corsMiddleware())

	pcHandler := handler.NewProductCategoryHandler(repo, st, log)
	usrHandler := handler.NewUserHandler(repo, log)

	// Только REST API (Лабораторная 3)
	api := r.Group("/api")
	{
		// === Домен: Услуги (Product Categories) ===
		pc := api.Group("/product_categories")
		{
			pc.GET("", pcHandler.GetList)             // Список с фильтрацией
			pc.GET("/feed", pcHandler.GetFeed)        // Лента (одна карточка)
			pc.GET("/draft", pcHandler.GetDraft)      // Получение черновика
			pc.POST("", pcHandler.Create)             // Добавление карточки с файлами
			pc.PUT("/:id/publish", pcHandler.Publish) // Публикация
			pc.DELETE("/:id", pcHandler.Delete)       // Удаление (soft)
			pc.POST("/:id/like", pcHandler.Like)      // Лайк (0/1)
		}

		// === Домен: Пользователи (Users) ===
		users := api.Group("/users")
		{
			users.POST("/register", usrHandler.Register)
			users.POST("/login", usrHandler.Login)
			users.POST("/logout", usrHandler.Logout)
		}
	}

	return r
}

func loggerMiddleware(log *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.WithFields(logrus.Fields{
			"status":  c.Writer.Status(),
			"method":  c.Request.Method,
			"path":    c.Request.URL.Path,
			"elapsed": time.Since(start).String(),
		}).Info("api")
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
