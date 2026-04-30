package handlers

import (
	"encoding/json"
	"errors"
	"log"

	"github.com/gin-gonic/gin"

	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

type analyzeReq struct {
	ResumeID       uint64          `json:"resume_id"`
	Content        json.RawMessage `json:"content"`
	MaxSuggestions int             `json:"max_suggestions"`
	MaxQuestions   int             `json:"max_questions"`
}

type rewriteReq struct {
	ResumeID uint64                   `json:"resume_id"`
	Content  json.RawMessage          `json:"content"`
	Answers  []services.RewriteAnswer `json:"answers"`
}

func resolveResumeContent(userID uint64, resumeID uint64, raw json.RawMessage) ([]byte, *models.Resume, error) {
	if len(raw) > 0 {
		return raw, nil, nil
	}
	if resumeID == 0 {
		return nil, nil, errInvalidAIContent
	}

	var r models.Resume
	if err := services.DB.First(&r, resumeID).Error; err != nil {
		return nil, nil, errResumeNotFound
	}
	if r.UserID != userID {
		return nil, nil, errUnauthorizedResume
	}
	return r.Content, &r, nil
}

var (
	errInvalidAIContent   = errors.New("invalid ai content")
	errResumeNotFound     = errors.New("resume not found")
	errUnauthorizedResume = errors.New("unauthorized resume")
)

func handleResolveResumeContentErr(c *gin.Context, err error) bool {
	switch err {
	case errInvalidAIContent:
		fail(c, 400, "content or resume_id required")
	case errResumeNotFound:
		fail(c, 400, "resume not found")
	case errUnauthorizedResume:
		fail(c, 401, "unauthorized")
	default:
		fail(c, 500, "resume content resolve failed")
	}
	return true
}

func AnalyzeResume(c *gin.Context) {
	userID := userIDFromContext(c)

	var req analyzeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}

	content, _, err := resolveResumeContent(userID, req.ResumeID, req.Content)
	if err != nil {
		handleResolveResumeContentErr(c, err)
		return
	}

	maxSuggestions := req.MaxSuggestions
	if maxSuggestions <= 0 {
		maxSuggestions = 6
	} else if maxSuggestions > 10 {
		maxSuggestions = 10
	}

	maxQuestions := req.MaxQuestions
	if maxQuestions <= 0 {
		maxQuestions = 5
	} else if maxQuestions > 8 {
		maxQuestions = 8
	}

	raw, parsed, err := services.AnalyzeContent(c.Request.Context(), content, maxSuggestions, maxQuestions)
	if err != nil {
		log.Printf("AnalyzeContent failed: user_id=%d resume_id=%d err=%v", userID, req.ResumeID, err)
		fail(c, 500, "ai provider error")
		return
	}

	var reportID uint64
	if req.ResumeID != 0 {
		ar := models.AiReport{
			ResumeID: req.ResumeID,
			UserID:   userID,
			Analysis: raw,
		}
		if err := services.DB.Create(&ar).Error; err != nil {
			fail(c, 500, "save analysis failed")
			return
		}
		reportID = ar.ID
	}

	if parsed != nil {
		ok(c, gin.H{
			"summary":          parsed.Summary,
			"overall_score":    parsed.OverallScore,
			"score_breakdown":  parsed.ScoreBreakdown,
			"suggestions":      parsed.Suggestions,
			"advice":           parsed.Advice,
			"module_questions": parsed.ModuleQuestions,
			"ai_report_id":     reportID,
		})
		return
	}

	ok(c, gin.H{"analysis": raw, "ai_report_id": reportID})
}

func RewriteResumeByAI(c *gin.Context) {
	userID := userIDFromContext(c)

	var req rewriteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}
	if len(req.Answers) == 0 {
		fail(c, 400, "answers required")
		return
	}

	content, _, err := resolveResumeContent(userID, req.ResumeID, req.Content)
	if err != nil {
		handleResolveResumeContentErr(c, err)
		return
	}

	raw, revised, changedModules, summary, err := services.RewriteResumeContent(c.Request.Context(), content, req.Answers)
	if err != nil {
		log.Printf("RewriteResumeContent failed: user_id=%d resume_id=%d err=%v", userID, req.ResumeID, err)
		fail(c, 500, "ai rewrite error")
		return
	}

	ok(c, gin.H{
		"summary":         summary,
		"changed_modules": changedModules,
		"revised_content": revised,
		"analysis":        raw,
	})
}
