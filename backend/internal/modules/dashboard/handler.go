package dashboard

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/dashboard", h.GetInfo)
}

func (h *Handler) GetInfo(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetInfo())
}
