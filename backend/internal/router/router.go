package router

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "smartresume-backend/config"
    "smartresume-backend/internal/handlers"
    "smartresume-backend/internal/middleware"
)

func New(cfg *config.Config) *gin.Engine {
    r := gin.New()
    r.Use(gin.Logger(), gin.Recovery())

    r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

    api := r.Group("/api")
    {
        auth := api.Group("/auth")
        {
            auth.POST("/register", handlers.Register)
            auth.POST("/login", handlers.Login)
        }

        resumes := api.Group("/resumes")
        resumes.Use(middleware.JWTAuth(cfg.JwtSecret))
        {
            resumes.GET("", handlers.ListResumes)
            resumes.POST("", handlers.CreateResume)
            resumes.GET("/:id", handlers.GetResume)
            resumes.PUT("/:id", handlers.UpdateResume)
        }

        ai := api.Group("/ai")
        ai.Use(middleware.JWTAuth(cfg.JwtSecret))
        {
            ai.POST("/analyze", handlers.AnalyzeResume)
        }
    }

    return r
}
