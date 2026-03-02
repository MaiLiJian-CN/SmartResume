package handlers

import (
	"encoding/json"
	"sort"

	"github.com/gin-gonic/gin"

	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

type templateResp struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Thumbnail     string                 `json:"thumbnail"`
	SchemaVersion uint8                  `json:"schema_version"`
	Content       map[string]interface{} `json:"content"`
}

func ListTemplates(c *gin.Context) {
	var rows []models.ResumeTemplate
	if err := services.DB.Order("id asc").Find(&rows).Error; err != nil {
		fail(c, 500, "query failed")
		return
	}

	items := make([]templateResp, 0, len(rows))
	for _, t := range rows {
		var content map[string]interface{}
		if len(t.Content) > 0 {
			normalized, err := services.NormalizeResumeContentToV2(json.RawMessage(t.Content))
			if err == nil {
				_ = json.Unmarshal(normalized, &content)
			} else {
				_ = json.Unmarshal(t.Content, &content)
			}
		}
		items = append(items, templateResp{
			ID:            t.ID,
			Name:          t.Name,
			Description:   t.Description,
			Thumbnail:     t.Thumbnail,
			SchemaVersion: t.SchemaVersion,
			Content:       content,
		})
	}

	// If DB returns unordered for any reason, keep response stable.
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	ok(c, gin.H{"items": items})
}
