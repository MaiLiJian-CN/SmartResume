package handlers

import (
	"encoding/json"
	"log"

	"github.com/gin-gonic/gin"

	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

type analyzeReq struct {
	ResumeID       uint64          `json:"resume_id"`
	Content        json.RawMessage `json:"content"`
	MaxSuggestions int             `json:"max_suggestions"`
}

func AnalyzeResume(c *gin.Context) {
	userID := userIDFromContext(c)

	var req analyzeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}

	// determine content: prefer provided content, otherwise fetch by resume_id
	var content []byte
	if len(req.Content) > 0 {
		content = req.Content
	} else if req.ResumeID != 0 {
		var r models.Resume
		if err := services.DB.First(&r, req.ResumeID).Error; err != nil {
			fail(c, 400, "resume not found")
			return
		}
		if r.UserID != userID {
			fail(c, 401, "unauthorized")
			return
		}
		content = r.Content
	} else {
		fail(c, 400, "content or resume_id required")
		return
	}

	maxSuggestions := req.MaxSuggestions
	if maxSuggestions <= 0 {
		maxSuggestions = 6
	} else if maxSuggestions > 10 {
		maxSuggestions = 10
	}

	// call AI service
	raw, parsed, err := services.AnalyzeContent(c.Request.Context(), content, maxSuggestions)
	if err != nil {
		log.Printf("AnalyzeContent failed: user_id=%d resume_id=%d err=%v", userID, req.ResumeID, err)
		fail(c, 500, "ai provider error")
		return
	}

	// save report (store raw or parsed as JSON)
	ar := models.AiReport{
		ResumeID: req.ResumeID,
		UserID:   userID,
		Analysis: raw,
	}
	if err := services.DB.Create(&ar).Error; err != nil {
		// non-fatal: log and continue
		fail(c, 500, "save analysis failed")
		return
	}

	// build response
	if parsed != nil {
		ok(c, gin.H{"summary": parsed.Summary, "overall_score": parsed.OverallScore, "score_breakdown": parsed.ScoreBreakdown, "suggestions": parsed.Suggestions, "advice": parsed.Advice, "ai_report_id": ar.ID})
		return
	}

	ok(c, gin.H{"analysis": raw, "ai_report_id": ar.ID})
}
