package pcadreq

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
	g := rg.Group("/pcadreq")
	g.GET("", h.List)
	g.GET("/:cod", h.Get)
	g.POST("", h.Create)
	g.PUT("/:cod", h.Update)
	g.DELETE("/:cod/cascade", h.DeleteCascade)
	g.DELETE("/:cod", h.Delete)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	skipCount := c.Query("skip_count") == "1"

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page:      page,
		PageSize:  pageSize,
		Search:    c.Query("search"),
		SkipCount: skipCount,
		AfterCod:  strings.TrimSpace(c.Query("after_cod")),
		BeforeCod: strings.TrimSpace(c.Query("before_cod")),
		LastPage:  c.Query("last") == "1",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.PCadReq]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("cod"))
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
	var req dto.PCadReqCreateRequest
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
	var req dto.PCadReqUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	ok, err := h.service.Update(c.Request.Context(), c.Param("cod"), req)
	if err != nil {
		if msg, ok := DeleteBlockedMessage(err); ok {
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
	ok, err := h.service.Delete(c.Request.Context(), c.Param("cod"))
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

func (h *Handler) DeleteCascade(c *gin.Context) {
	err := h.service.DeleteCascade(c.Request.Context(), c.Param("cod"))
	if err != nil {
		if msg, ok := DeleteBlockedMessage(err); ok {
			c.JSON(http.StatusConflict, dto.MessageResponse{Message: msg})
			return
		}
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "registro não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "registro excluído"})
}
