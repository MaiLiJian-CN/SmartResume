package handlers

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"

	"gorm.io/datatypes"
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

	if req.Title == "" {
		req.Title = "默认简历"
	}
	content, err := services.NormalizeResumeContentToV2(req.Content)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	v2, _ := services.ParseResumeContentV2(json.RawMessage(content))

	item := models.Resume{
		UserID:        userID,
		Title:         req.Title,
		SchemaVersion: 2,
		TemplateID:    services.TemplateIDFromV2(v2),
		Content:       content,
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

	// Always return v2 content to the frontend editor.
	if normalized, err := services.NormalizeResumeContentToV2(json.RawMessage(item.Content)); err == nil {
		item.Content = datatypes.JSON(normalized)
		item.SchemaVersion = 2
		if v2, err2 := services.ParseResumeContentV2(json.RawMessage(normalized)); err2 == nil {
			item.TemplateID = services.TemplateIDFromV2(v2)
		}

		// Optional write-back: GET /api/resumes/:id?upgrade=1
		if c.Query("upgrade") == "1" {
			_ = services.DB.Model(&models.Resume{}).
				Where("id = ? AND user_id = ?", id, userID).
				Updates(map[string]any{
					"content":        item.Content,
					"schema_version": item.SchemaVersion,
					"template_id":    item.TemplateID,
				}).Error
		}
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

	content, err := services.NormalizeResumeContentToV2(req.Content)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	v2, _ := services.ParseResumeContentV2(json.RawMessage(content))

	item.Title = req.Title
	item.SchemaVersion = 2
	item.TemplateID = services.TemplateIDFromV2(v2)
	item.Content = content

	if err := services.DB.Save(&item).Error; err != nil {
		fail(c, 500, "update failed")
		return
	}

	ok(c, gin.H{"item": item})
}
