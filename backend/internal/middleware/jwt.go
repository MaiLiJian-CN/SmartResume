package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"

    "smartresume-backend/internal/services"
)

func JWTAuth(secret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")
        if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "missing token"})
            return
        }

        tokenStr := strings.TrimPrefix(auth, "Bearer ")
        claims, err := services.ParseToken(secret, tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid token"})
            return
        }

        c.Set("user_id", claims.UserID)
        c.Next()
    }
}
