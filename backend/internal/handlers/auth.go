package handlers

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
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

func Register(c *gin.Context) {
    var req registerReq
    if err := c.ShouldBindJSON(&req); err != nil {
        fail(c, 400, "invalid payload")
        return
    }

    req.Email = strings.TrimSpace(req.Email)
    req.Nickname = strings.TrimSpace(req.Nickname)
    if req.Email == "" || req.Password == "" || req.Nickname == "" {
        fail(c, 400, "missing fields")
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
        fail(c, 409, "email already exists")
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

    req.Email = strings.TrimSpace(req.Email)
    if req.Email == "" || req.Password == "" {
        fail(c, 400, "missing fields")
        return
    }

    var user models.User
    if err := services.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
        fail(c, 401, "invalid credentials")
        return
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        fail(c, 401, "invalid credentials")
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
