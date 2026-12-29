package pireqpar

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/busato/hub/backend/internal/apperrors"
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
	g := rg.Group("/pireqpar")
	g.GET("", h.List)
	g.GET("/sum-valor-vinculado", h.SumValorVinculado)
	g.GET("/:cod/:parcela", h.Get)
	g.POST("", h.Create)
	g.PUT("/:cod/:parcela", h.Update)
	g.DELETE("/:cod/:parcela", h.Delete)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	afterParcela, _ := strconv.Atoi(c.Query("after_parcela"))
	beforeParcela, _ := strconv.Atoi(c.Query("before_parcela"))

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page:          page,
		PageSize:      pageSize,
		PCadReqCod:    strings.TrimSpace(c.Query("pcadreq_cod")),
		SkipCount:     c.Query("skip_count") == "1",
		AfterParcela:  afterParcela,
		BeforeParcela: beforeParcela,
		LastPage:      c.Query("last") == "1",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.PIReqPar]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) SumValorVinculado(c *gin.Context) {
	pcadreqCod := strings.TrimSpace(c.Query("pcadreq_cod"))
	if pcadreqCod == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pcadreq_cod é obrigatório"})
		return
	}
	sum, err := h.service.SumValorVinculado(c.Request.Context(), pcadreqCod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PIReqParSumValorVinculado{SumValorVinculado: sum})
}

func (h *Handler) Get(c *gin.Context) {
	parcela, err := strconv.Atoi(c.Param("parcela"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "parcela inválida"})
		return
	}
	item, err := h.service.Get(c.Request.Context(), c.Param("cod"), parcela)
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
	var req dto.PIReqParCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	if err := h.service.Create(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, dto.MessageResponse{Message: "registro criado"})
}

func (h *Handler) Update(c *gin.Context) {
	parcela, err := strconv.Atoi(c.Param("parcela"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "parcela inválida"})
		return
	}
	var req dto.PIReqParUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	ok, err := h.service.Update(c.Request.Context(), c.Param("cod"), parcela, req)
	if err != nil {
		if msg, ok := apperrors.OperationBlockedMessage(err); ok {
			c.JSON(http.StatusConflict, dto.MessageResponse{Message: msg})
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
	parcela, err := strconv.Atoi(c.Param("parcela"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "parcela inválida"})
		return
	}
	ok, err := h.service.Delete(c.Request.Context(), c.Param("cod"), parcela)
	if err != nil {
		if msg, ok := apperrors.OperationBlockedMessage(err); ok {
			c.JSON(http.StatusConflict, dto.MessageResponse{Message: msg})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "registro não encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "registro excluído"})
}
