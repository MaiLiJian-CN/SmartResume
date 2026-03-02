package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

type resumePreviewByContentReq struct {
	Title   string          `json:"title"`
	Content json.RawMessage `json:"content"`
}

func requestBaseURL(c *gin.Context) string {
	if cfg != nil && strings.TrimSpace(cfg.PublicBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/")
	}

	// If the frontend is calling this API from a browser, Origin is the most reliable public base.
	if origin := strings.TrimSpace(c.GetHeader("Origin")); origin != "" {
		if u, err := url.Parse(origin); err == nil && u.Scheme != "" && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}
	// Fallback to Referer.
	if ref := strings.TrimSpace(c.GetHeader("Referer")); ref != "" {
		if u, err := url.Parse(ref); err == nil && u.Scheme != "" && u.Host != "" {
			return u.Scheme + "://" + u.Host
		}
	}

	// Prefer reverse-proxy headers so we don't generate http URLs behind TLS-terminating proxies.
	proto := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto"))
	if proto != "" {
		if i := strings.Index(proto, ","); i >= 0 {
			proto = strings.TrimSpace(proto[:i])
		}
	} else if c.Request.TLS != nil {
		proto = "https"
	} else {
		proto = "http"
	}

	host := strings.TrimSpace(c.GetHeader("X-Forwarded-Host"))
	if host != "" {
		if i := strings.Index(host, ","); i >= 0 {
			host = strings.TrimSpace(host[:i])
		}
	} else {
		host = c.Request.Host
	}

	return proto + "://" + host
}

func ResumePreviewHTMLByContent(c *gin.Context) {
	var req resumePreviewByContentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}
	if len(req.Content) == 0 {
		fail(c, 400, "missing content")
		return
	}

	normalized, err := services.NormalizeResumeContentToV2(req.Content)
	if err != nil {
		fail(c, 400, "invalid resume content")
		return
	}
	v2, err := services.ParseResumeContentV2(json.RawMessage(normalized))
	if err != nil {
		fail(c, 400, "invalid resume content")
		return
	}

	baseURL := requestBaseURL(c)
	html, err := services.RenderResumeHTML(v2, strings.TrimSpace(req.Title), baseURL)
	if err != nil {
		fail(c, 500, "render failed")
		return
	}

	ok(c, gin.H{"html": html})
}

func ResumePreviewHTML(c *gin.Context) {
	userID := userIDFromContext(c)

	var item models.Resume
	if err := services.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&item).Error; err != nil {
		fail(c, 404, "not found")
		return
	}

	normalized, err := services.NormalizeResumeContentToV2(json.RawMessage(item.Content))
	if err != nil {
		fail(c, 400, "invalid resume content")
		return
	}
	v2, err := services.ParseResumeContentV2(json.RawMessage(normalized))
	if err != nil {
		fail(c, 400, "invalid resume content")
		return
	}

	baseURL := requestBaseURL(c)

	html, err := services.RenderResumeHTML(v2, item.Title, baseURL)
	if err != nil {
		fail(c, 500, "render failed")
		return
	}

	ok(c, gin.H{"html": html})
}

func ExportResumePDF(c *gin.Context) {
	userID := userIDFromContext(c)

	var item models.Resume
	if err := services.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&item).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "not found"})
		return
	}

	normalized, err := services.NormalizeResumeContentToV2(json.RawMessage(item.Content))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid resume content"})
		return
	}
	v2, err := services.ParseResumeContentV2(json.RawMessage(normalized))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid resume content"})
		return
	}

	baseURL := requestBaseURL(c)

	html, err := services.RenderResumeHTML(v2, item.Title, baseURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "render failed"})
		return
	}

	pdf, err := services.RenderPDFWithChrome(html)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": fmt.Sprintf("pdf failed: %v", err)})
		return
	}

	filename := fmt.Sprintf("resume-%d.pdf", item.ID)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Data(http.StatusOK, "application/pdf", pdf)
}
