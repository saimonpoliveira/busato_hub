package spessoas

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
	g := rg.Group("/spessoas")
	g.GET("", h.List)
	g.GET("/:cod", h.Get)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.List(
		c.Request.Context(),
		page,
		pageSize,
		c.Query("search"),
		parseComAdiantamento(c.Query("com_adiantamento")),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.SPessoas]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("cod"), parseComAdiantamento(c.Query("com_adiantamento")))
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
