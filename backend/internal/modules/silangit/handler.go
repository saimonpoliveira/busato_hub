package silangit

import (
	"net/http"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/silangit", h.List)
}

func (h *Handler) List(c *gin.Context) {
	objKey := c.Query("obj")
	if objKey == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "obj é obrigatório"})
		return
	}

	items, err := h.service.ListByObj(c.Request.Context(), objKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.SilangitListResponse{Items: items})
}
