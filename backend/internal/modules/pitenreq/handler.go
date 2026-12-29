package pitenreq

import (
	"net/http"
	"strconv"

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
	g := rg.Group("/pitenreq")
	g.GET("", h.List)
	g.GET("/:cod/:seq", h.Get)
	g.POST("", h.Create)
	g.PUT("/:cod/:seq", h.Update)
	g.DELETE("/:cod/:seq", h.Delete)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	afterSeq, _ := strconv.Atoi(c.Query("after_seq"))
	beforeSeq, _ := strconv.Atoi(c.Query("before_seq"))

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page:       page,
		PageSize:   pageSize,
		PCadReqCod: c.Query("pcadreq_cod"),
		SkipCount:  c.Query("skip_count") == "1",
		AfterSeq:   afterSeq,
		BeforeSeq:  beforeSeq,
		LastPage:   c.Query("last") == "1",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.PItenReq]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	seq, err := strconv.Atoi(c.Param("seq"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "seq inválido"})
		return
	}
	item, err := h.service.Get(c.Request.Context(), c.Param("cod"), seq)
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
	var req dto.PItenReqCreateRequest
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
	seq, err := strconv.Atoi(c.Param("seq"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "seq inválido"})
		return
	}
	var req dto.PItenReqUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	ok, err := h.service.Update(c.Request.Context(), c.Param("cod"), seq, req)
	if err != nil {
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
	seq, err := strconv.Atoi(c.Param("seq"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "seq inválido"})
		return
	}
	ok, err := h.service.Delete(c.Request.Context(), c.Param("cod"), seq)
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
