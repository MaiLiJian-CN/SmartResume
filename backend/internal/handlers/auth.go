package handlers

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type resetPasswordReq struct {
	Nickname        string `json:"nickname"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

func Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Nickname = strings.TrimSpace(req.Nickname)
	if req.Email == "" || req.Password == "" || req.Nickname == "" {
		fail(c, 400, "missing fields")
		return
	}
	if !services.IsValidEmail(req.Email) {
		fail(c, 400, "invalid email")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "password hash failed")
		return
	}

	user := models.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		Nickname:     req.Nickname,
	}

	if err := services.DB.Create(&user).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			fail(c, 409, "email already exists")
			return
		}
		fail(c, 500, "create user failed")
		return
	}

	token, err := services.GenerateToken(cfg.JwtSecret, user.ID, user.Email)
	if err != nil {
		fail(c, 500, "token error")
		return
	}

	ok(c, gin.H{
		"token": token,
		"user":  user,
	})
}

func Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		fail(c, 400, "missing fields")
		return
	}
	if !services.IsValidEmail(req.Email) {
		fail(c, 400, "invalid email")
		return
	}

	var user models.User
	if err := services.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		fail(c, 401, "invalid credentials")
		return
	}

	now := time.Now()
	if user.LockedUntil != nil && now.Before(*user.LockedUntil) {
		fail(c, 429, "too many failed attempts, try again later")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		// Only lock the user if they fail too many times within a short window.
		// Requirement: if the last failed attempt is older than 3 minutes, reset the counter.
		const failWindow = 3 * time.Minute
		const lockDuration = 5 * time.Minute
		const maxFails = 5

		if user.LastLoginFailAt == nil || now.Sub(*user.LastLoginFailAt) > failWindow {
			user.LoginFailCount = 1
		} else {
			if user.LoginFailCount < 255 {
				user.LoginFailCount++
			}
		}
		user.LastLoginFailAt = &now

		if user.LoginFailCount >= maxFails {
			until := now.Add(lockDuration)
			user.LockedUntil = &until
			user.LoginFailCount = maxFails
		}

		_ = services.DB.Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]any{
			"login_fail_count":   user.LoginFailCount,
			"last_login_fail_at": user.LastLoginFailAt,
			"locked_until":       user.LockedUntil,
			"updated_at":         now,
		}).Error

		if user.LockedUntil != nil && now.Before(*user.LockedUntil) {
			fail(c, 429, "too many failed attempts, try again later")
			return
		}

		fail(c, 401, "invalid credentials")
		return
	}

	if user.LoginFailCount != 0 || user.LockedUntil != nil {
		_ = services.DB.Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]any{
			"login_fail_count":   0,
			"last_login_fail_at": nil,
			"locked_until":       nil,
			"updated_at":         now,
		}).Error
		user.LoginFailCount = 0
		user.LastLoginFailAt = nil
		user.LockedUntil = nil
	}

	token, err := services.GenerateToken(cfg.JwtSecret, user.ID, user.Email)
	if err != nil {
		fail(c, 500, "token error")
		return
	}

	ok(c, gin.H{
		"token": token,
		"user":  user,
	})
}

// ResetPassword allows a user to reset password by providing matching nickname and email.
// Request: {"nickname":"many","email":"a@b.com","password":"123456","confirm_password":"123456"}
func ResetPassword(c *gin.Context) {
	var req resetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "invalid payload")
		return
	}

	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Nickname == "" || req.Email == "" || req.Password == "" || req.ConfirmPassword == "" {
		fail(c, 400, "missing fields")
		return
	}
	if !services.IsValidEmail(req.Email) {
		fail(c, 400, "invalid email")
		return
	}
	if req.Password != req.ConfirmPassword {
		fail(c, 400, "passwords do not match")
		return
	}
	if len(req.Password) < 6 {
		fail(c, 400, "password too short")
		return
	}

	var user models.User
	if err := services.DB.Where("nickname = ? AND email = ?", req.Nickname, req.Email).First(&user).Error; err != nil {
		fail(c, 400, "user not found")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "password hash failed")
		return
	}

	now := time.Now()
	if err := services.DB.Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]any{
		"password_hash":     string(hash),
		"login_fail_count":  0,
		"last_login_fail_at": nil,
		"locked_until":       nil,
		"updated_at":         now,
	}).Error; err != nil {
		fail(c, 500, "update password failed")
		return
	}

	ok(c, gin.H{"message": "ok"})
}
