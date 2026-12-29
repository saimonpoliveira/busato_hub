package dashboards

import (
	"errors"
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
	g := rg.Group("/dashboards")
	g.GET("", h.List)
	// /:id/view antes de /:id para o Gin não tratar "view" como id.
	g.GET("/:id/view", h.GetView)
	g.GET("/:id", h.Get)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)

	w := rg.Group("/widgets")
	w.GET("", h.ListWidgets)
	w.GET("/:id", h.GetWidget)
	w.POST("", h.CreateWidget)
	w.PUT("/:id", h.UpdateWidget)
	w.DELETE("/:id", h.DeleteWidget)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page: page, PageSize: pageSize, Search: c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DashboardBoard]{
		Items: items, Total: total, Page: page, PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	item, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "dashboard não encontrado"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) GetView(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	item, err := h.service.GetView(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "dashboard não encontrado ou inativo"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.DashboardBoardCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.DashboardBoardUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	updated, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "dashboard não encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "dashboard atualizado"})
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	removed, err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !removed {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "dashboard não encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "dashboard excluído"})
}

func (h *Handler) ListWidgets(c *gin.Context) {
	dashboardID, err := strconv.Atoi(c.Query("dashboard_id"))
	if err != nil || dashboardID <= 0 {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "dashboard_id é obrigatório"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.ListWidgets(c.Request.Context(), WidgetListParams{
		Page: page, PageSize: pageSize, DashboardID: dashboardID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.Widget]{
		Items: items, Total: total, Page: page, PageSize: pageSize,
	})
}

func (h *Handler) GetWidget(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	item, err := h.service.GetWidget(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "widget não encontrado"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateWidget(c *gin.Context) {
	var req dto.WidgetCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	item, err := h.service.CreateWidget(c.Request.Context(), req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateWidget(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.WidgetUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	updated, err := h.service.UpdateWidget(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, err)
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "widget não encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "widget atualizado"})
}

func (h *Handler) DeleteWidget(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	removed, err := h.service.DeleteWidget(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !removed {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "widget não encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "widget excluído"})
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return 0, false
	}
	return id, true
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrDashboardInexistente):
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: err.Error()})
	case isValidationError(err):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
	}
}

func isValidationError(err error) bool {
	for _, sentinel := range []error{
		ErrNomeObrigatorio,
		ErrNomeMuitoLongo,
		ErrDescricaoMuitoLonga,
		ErrCardObrigatorio,
		ErrCardInexistente,
		ErrTituloMuitoLongo,
		ErrPosicaoInvalida,
		ErrSpanInvalido,
	} {
		if errors.Is(err, sentinel) {
			return true
		}
	}
	return false
}
