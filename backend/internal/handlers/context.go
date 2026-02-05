package handlers

import "github.com/gin-gonic/gin"

func userIDFromContext(c *gin.Context) uint64 {
    v, ok := c.Get("user_id")
    if !ok {
        return 0
    }
    switch t := v.(type) {
    case uint64:
        return t
    case int64:
        return uint64(t)
    case int:
        return uint64(t)
    default:
        return 0
    }
}
