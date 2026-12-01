package access

import (
	"net/http"
	"strings"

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
	g := rg.Group("/access")
	g.GET("/screens", h.ListScreens)
	g.GET("/modules", h.ListModules)
	g.GET("/me", h.GetMyAccess)
	g.GET("/users/:userId", h.GetUserAccess)
	g.PUT("/users/:userId", h.SetUserAccess)
}

func (h *Handler) ListScreens(c *gin.Context) {
	screens, err := h.service.ListScreens(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, screens)
}

func (h *Handler) ListModules(c *gin.Context) {
	modules, err := h.service.ListModules(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, modules)
}

func (h *Handler) GetMyAccess(c *gin.Context) {
	userID := c.GetString("userID")
	access, err := h.service.GetMyAccess(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, access)
}

func (h *Handler) GetUserAccess(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	access, err := h.service.GetUserAccess(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, access)
}

func (h *Handler) SetUserAccess(c *gin.Context) {
	userID := strings.TrimSpace(c.Param("userId"))
	var req dto.UserScreenAccessUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	if err := h.service.SetUserAccess(c.Request.Context(), userID, req.ScreenIDs); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "permissões atualizadas"})
}
