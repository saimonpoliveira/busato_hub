package pireqparadiant

import (
	"errors"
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
	g := rg.Group("/pireqpar-adiant")
	g.GET("", h.List)
	g.GET("/:recnum", h.Get)
	g.POST("", h.Create)
	g.PUT("/:recnum", h.Update)
	g.DELETE("/:recnum", h.Delete)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	pcadreqCod := strings.TrimSpace(c.Query("pcadreq_cod"))
	if pcadreqCod == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pcadreq_cod é obrigatório"})
		return
	}

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page:       page,
		PageSize:   pageSize,
		PCadReqCod: pcadreqCod,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.PIReqParAdiant]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	recnum, err := strconv.Atoi(c.Param("recnum"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "recnum inválido"})
		return
	}

	item, err := h.service.Get(c.Request.Context(), recnum)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "registro não encontrado"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.PIReqParAdiantCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		if isPireqparAdiantValidationError(err) {
			c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: serviceErrorMessage(err)})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	recnum, err := strconv.Atoi(c.Param("recnum"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "recnum inválido"})
		return
	}

	var req dto.PIReqParAdiantUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	ok, err := h.service.Update(c.Request.Context(), recnum, req)
	if err != nil {
		if isPireqparAdiantValidationError(err) {
			c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: serviceErrorMessage(err)})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "registro não encontrado"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "registro atualizado"})
}

func (h *Handler) Delete(c *gin.Context) {
	recnum, err := strconv.Atoi(c.Param("recnum"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "recnum inválido"})
		return
	}

	ok, err := h.service.Delete(c.Request.Context(), recnum)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "registro não encontrado"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "registro excluído"})
}

func isPireqparAdiantValidationError(err error) bool {
	return errors.Is(err, ErrParcelaInvalida) ||
		errors.Is(err, ErrDuplicado) ||
		errors.Is(err, ErrVlrVinculadoExcedeParcela) ||
		errors.Is(err, ErrVlrVinculadoExcedePagto) ||
		errors.Is(err, ErrDescontoVinculadoExcedeValor) ||
		errors.Is(err, ErrDescontoVinculadoExcedeAdiantamento)
}
