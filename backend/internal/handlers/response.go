package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type APIResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

func ok(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "ok", Data: data})
}

func fail(c *gin.Context, code int, message string) {
    c.JSON(http.StatusOK, APIResponse{Code: code, Message: message})
}
