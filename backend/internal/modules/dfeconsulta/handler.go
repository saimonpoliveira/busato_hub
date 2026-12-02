package dfeconsulta

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/dfeempresa"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/dfe-consulta", h.List)
}

func (h *Handler) List(c *gin.Context) {
	empresaID, err := strconv.Atoi(c.Query("empresa_id"))
	if err != nil || empresaID <= 0 {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "informe a empresa"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.List(c.Request.Context(), empresaID, ListParams{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DfeNota]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, dfeempresa.ErrEmpresaNaoEncontrada):
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: err.Error()})
	case errors.Is(err, ErrSemBase), errors.Is(err, ErrTabelaAusente):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusBadGateway, dto.MessageResponse{Message: err.Error()})
	}
}
