package fpagrec

import (
	"net/http"
	"strconv"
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
	g := rg.Group("/fpagrec/adiantamentos")
	g.GET("", h.List)
	// Query params evitam 404 quando DPR_DOCUM contém "/" (Gin decodifica %2F no path).
	g.GET("/item", h.Get)
}

func (h *Handler) List(c *gin.Context) {
	pesCodigo := strings.TrimSpace(c.Query("pes_codigo"))
	if pesCodigo == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pes_codigo é obrigatório"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.ListAdiantamentos(
		c.Request.Context(),
		pesCodigo,
		page,
		pageSize,
		c.Query("search"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.FPagRecAdiantamento]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	pesCodigo := strings.TrimSpace(c.Query("pes_codigo"))
	docum := strings.TrimSpace(c.Query("dpr_docum"))
	if pesCodigo == "" || docum == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pes_codigo e dpr_docum são obrigatórios"})
		return
	}

	item, err := h.service.GetAdiantamento(c.Request.Context(), pesCodigo, docum)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "adiantamento não encontrado"})
		return
	}

	c.JSON(http.StatusOK, item)
}
