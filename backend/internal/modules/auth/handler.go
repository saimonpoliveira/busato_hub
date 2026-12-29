package auth

import (
	"errors"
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

func (h *Handler) RegisterPublicRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/login", h.Login)
}

func (h *Handler) RegisterProtectedRoutes(rg *gin.RouterGroup) {
	rg.GET("/auth/me", h.Me)
}

func (h *Handler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "id e senha são obrigatórios"})
		return
	}

	token, userID, err := h.service.Login(c.Request.Context(), strings.TrimSpace(req.ID), req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: err.Error()})
			return
		}
		if errors.Is(err, ErrDatabaseLogin) {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: ErrDatabaseLogin.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		Token:  token,
		UserID: userID,
	})
}

func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("userID")
	c.JSON(http.StatusOK, dto.AuthUserResponse{
		UserID: userID.(string),
	})
}
