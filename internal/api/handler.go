package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct{}

func NewHandler(engine *gin.Engine) *Handler {

	handler := &Handler{}
	engine.GET("/health", handler.Health)
	return handler
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
