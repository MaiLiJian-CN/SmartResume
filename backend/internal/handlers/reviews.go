package handlers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

type createReviewReq struct {
	Content string `json:"content"`
}

type reviewItem struct {
	ID        uint64 `json:"id"`
	Content   string `json:"content"`
	Nickname  string `json:"nickname"`
	CreatedAt string `json:"created_at"`
}

func ListReviews(c *gin.Context) {
	// Keep it simple for now: latest 50.
	// Dashboard is already behind auth in this project, but data isn't sensitive.
	type row struct {
		ID        uint64
		Content   string
		Nickname  string
		CreatedAt string
	}

	var rows []row
	if err := services.DB.Table("reviews r").
		Select("r.id, r.content, u.nickname, DATE_FORMAT(r.created_at, '%Y-%m-%d %H:%i:%s') as created_at").
		Joins("JOIN users u ON u.id = r.user_id").
		Order("r.id desc").
		Limit(50).
		Scan(&rows).Error; err != nil {
		fail(c, 500, "query failed")
		return
	}

	items := make([]reviewItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, reviewItem{
			ID:        r.ID,
			Content:   r.Content,
			Nickname:  r.Nickname,
			CreatedAt: r.CreatedAt,
		})
	}
	ok(c, gin.H{"items": items})
}

func CreateReview(c *gin.Context) {
	userID := userIDFromContext(c)

	var req createReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		fail(c, 400, "missing content")
		return
	}
	if len(req.Content) > 2000 {
		fail(c, 400, "content too long")
		return
	}

	var user models.User
	if err := services.DB.Select("id", "nickname").Where("id = ?", userID).First(&user).Error; err != nil {
		fail(c, 401, "invalid token")
		return
	}

	r := models.Review{
		UserID:  userID,
		Content: req.Content,
	}
	if err := services.DB.Create(&r).Error; err != nil {
		fail(c, 500, "create failed")
		return
	}

	ok(c, gin.H{
		"item": reviewItem{
			ID:        r.ID,
			Content:   r.Content,
			Nickname:  user.Nickname,
			CreatedAt: r.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}
