package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"smartresume-backend/internal/services"
)

type uploadResp struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
}

func UploadAvatar(c *gin.Context) {
	userID := userIDFromContext(c)
	if userID == 0 {
		fail(c, http.StatusUnauthorized, "missing token")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "missing file")
		return
	}

	contentType := file.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		fail(c, http.StatusBadRequest, "only image files allowed")
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		// allowed
	default:
		ext = ".jpg"
	}

	scope := strings.TrimSpace(c.PostForm("scope"))
	if scope == "" {
		scope = "profile"
	}
	resumeID := strings.TrimSpace(c.PostForm("resume_id"))

	baseDir := filepath.Join(services.UploadsRootDir(), "user", strconv.FormatUint(userID, 10))
	relativeDir := filepath.Join("user", strconv.FormatUint(userID, 10))

	filename := ""
	switch scope {
	case "resume":
		if resumeID == "" {
			resumeID = "draft"
		}
		relativeDir = filepath.Join(relativeDir, "resume", resumeID)
		baseDir = filepath.Join(baseDir, "resume", resumeID)
		filename = "avatar" + ext
	default:
		relativeDir = filepath.Join(relativeDir, "profile")
		baseDir = filepath.Join(baseDir, "profile")
		filename = "profile" + ext
	}

	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		fail(c, http.StatusInternalServerError, "create upload dir failed")
		return
	}

	dst := filepath.Join(baseDir, filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		fail(c, http.StatusInternalServerError, "save file failed")
		return
	}

	ok(c, uploadResp{
		URL:      "/uploads/" + filepath.ToSlash(filepath.Join(relativeDir, filename)),
		Filename: filename,
	})
}
