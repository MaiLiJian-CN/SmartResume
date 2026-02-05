package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

    "smartresume-backend/internal/models"
    "smartresume-backend/internal/services"
)

type resumeReq struct {
    Title   string          `json:"title"`
    Content json.RawMessage `json:"content"`
}

func ListResumes(c *gin.Context) {
    userID := userIDFromContext(c)

    var items []models.Resume
    if err := services.DB.Where("user_id = ?", userID).Order("updated_at desc").Find(&items).Error; err != nil {
        fail(c, 500, "query failed")
        return
    }

    ok(c, gin.H{"items": items})
}

func CreateResume(c *gin.Context) {
    userID := userIDFromContext(c)

    var req resumeReq
    if err := c.ShouldBindJSON(&req); err != nil {
        fail(c, 400, "invalid payload")
        return
    }

    if req.Title == "" || len(req.Content) == 0 {
        fail(c, 400, "missing fields")
        return
    }

    item := models.Resume{
        UserID:  userID,
        Title:   req.Title,
        Content: req.Content,
    }

    if err := services.DB.Create(&item).Error; err != nil {
        fail(c, 500, "create failed")
        return
    }

    ok(c, gin.H{"item": item})
}

func GetResume(c *gin.Context) {
    userID := userIDFromContext(c)

    id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
    if id == 0 {
        fail(c, 400, "invalid id")
        return
    }

    var item models.Resume
    if err := services.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
        fail(c, 404, "not found")
        return
    }

    ok(c, gin.H{"item": item})
}

func UpdateResume(c *gin.Context) {
    userID := userIDFromContext(c)

    id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
    if id == 0 {
        fail(c, 400, "invalid id")
        return
    }

    var req resumeReq
    if err := c.ShouldBindJSON(&req); err != nil {
        fail(c, 400, "invalid payload")
        return
    }

    if req.Title == "" || len(req.Content) == 0 {
        fail(c, 400, "missing fields")
        return
    }

    var item models.Resume
    if err := services.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
        fail(c, 404, "not found")
        return
    }

    item.Title = req.Title
    item.Content = req.Content

    if err := services.DB.Save(&item).Error; err != nil {
        fail(c, 500, "update failed")
        return
    }

    ok(c, gin.H{"item": item})
}
