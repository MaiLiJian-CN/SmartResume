package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"smartresume-backend/config"
	"smartresume-backend/internal/handlers"
	"smartresume-backend/internal/middleware"
	"smartresume-backend/internal/services"
)

func New(cfg *config.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.MaxMultipartMemory = 2 << 20

	r.Static("/uploads", services.UploadsRootDir())

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	api := r.Group("/api")
	{
		api.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		api.GET("/templates", handlers.ListTemplates)

		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
			auth.POST("/reset_password", handlers.ResetPassword)
		}

		resumes := api.Group("/resumes")
		resumes.Use(middleware.JWTAuth(cfg.JwtSecret))
		{
			resumes.GET("", handlers.ListResumes)
			resumes.POST("", handlers.CreateResume)
			resumes.POST("/preview", handlers.ResumePreviewHTMLByContent)
			resumes.GET("/:id", handlers.GetResume)
			resumes.PUT("/:id", handlers.UpdateResume)
			resumes.GET("/:id/preview", handlers.ResumePreviewHTML)
			resumes.GET("/:id/export", handlers.ExportResumePDF)
		}

		ai := api.Group("/ai")
		ai.Use(middleware.JWTAuth(cfg.JwtSecret))
		{
			ai.POST("/analyze", handlers.AnalyzeResume)
			ai.POST("/rewrite", handlers.RewriteResumeByAI)
		}

		uploads := api.Group("/upload")
		uploads.Use(middleware.JWTAuth(cfg.JwtSecret))
		{
			uploads.POST("/avatar", handlers.UploadAvatar)
		}

		reviews := api.Group("/reviews")
		reviews.Use(middleware.JWTAuth(cfg.JwtSecret))
		{
			reviews.GET("", handlers.ListReviews)
			reviews.POST("", handlers.CreateReview)
		}
	}

	return r
}
