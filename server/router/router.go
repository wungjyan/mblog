package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wungjyan/mblog/server/handler"
	"github.com/wungjyan/mblog/server/middleware"
	"github.com/wungjyan/mblog/server/repo"
	"github.com/wungjyan/mblog/server/storage"
)

type Options struct {
	Pool    *pgxpool.Pool
	Storage storage.Storage
	MaxUploadBytes int64
}

func Setup(opts Options) *gin.Engine {
	r := gin.Default()

	userRepo := repo.NewUserRepo(opts.Pool)
	authHandler := &handler.AuthHandler{UserRepo: userRepo}
	uploadHandler := &handler.UploadHandler{
		Storage:      opts.Storage,
		MaxSizeBytes: opts.MaxUploadBytes,
	}

	// 本地存储时提供静态文件服务
	r.Static("/uploads", "./uploads")

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Public routes
	public := r.Group("/api")
	{
		public.GET("/posts", placeholder("list posts"))
		public.GET("/posts/:id", placeholder("get post"))
		public.GET("/posts/:id/comments", placeholder("list comments"))
		public.POST("/posts/:id/comments", placeholder("create comment"))
		public.POST("/auth/login", authHandler.Login)
	}

	// Admin routes (protected)
	admin := r.Group("/admin", middleware.AdminAuth())
	{
		admin.POST("/upload", uploadHandler.Upload)
		admin.POST("/posts", placeholder("create post"))
		admin.PUT("/posts/:id", placeholder("update post"))
		admin.DELETE("/posts/:id", placeholder("delete post"))
		admin.DELETE("/comments/:id", placeholder("delete comment"))
		admin.PUT("/auth/password", authHandler.ChangePassword)
	}

	return r
}

func placeholder(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, gin.H{"message": name + " not implemented yet"})
	}
}
