package handlers

import (
    "encoding/json"

    "github.com/gin-gonic/gin"

    "smartresume-backend/internal/models"
    "smartresume-backend/internal/services"
)

type analyzeReq struct {
    ResumeID uint64          `json:"resume_id"`
    Content  json.RawMessage `json:"content"`
}

func AnalyzeResume(c *gin.Context) {
    userID := userIDFromContext(c)

    var req analyzeReq
    if err := c.ShouldBindJSON(&req); err != nil {
        fail(c, 400, "invalid payload")
        return
    }

    // TODO: call GPT provider and generate analysis
    analysis := "【占位结果】请接入 GPT 接口生成分析结果。"

    if req.ResumeID != 0 {
        report := models.AiReport{
            ResumeID: req.ResumeID,
            UserID:   userID,
            Analysis: analysis,
        }
        if err := services.DB.Create(&report).Error; err != nil {
            fail(c, 500, "save analysis failed")
            return
        }
    }

    ok(c, gin.H{"analysis": analysis})
}
