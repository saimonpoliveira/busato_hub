package preferences

import (
	"errors"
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
	rg.GET("/preferences", h.Get)
	rg.PUT("/preferences", h.Update)
}

func (h *Handler) Get(c *gin.Context) {
	userID := c.GetString("userID")
	prefs, err := h.service.Get(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.UserPreferencesResponse(prefs))
}

func (h *Handler) Update(c *gin.Context) {
	userID := c.GetString("userID")

	var req dto.UpdateUserPreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "corpo da requisição inválido"})
		return
	}

	prefs, err := h.service.Update(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmptyPreferences):
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
		case errors.Is(err, ErrInvalidThemeMode):
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, dto.UserPreferencesResponse(prefs))
}
