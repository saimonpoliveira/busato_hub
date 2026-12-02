package datasource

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
	g := rg.Group("/datasources")
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/test", h.Test)
	g.POST("/:id/duplicate", h.Duplicate)

	p := rg.Group("/datasource-properties")
	p.GET("", h.ListProperties)
	p.GET("/:id", h.GetProperty)
	p.POST("", h.CreateProperty)
	p.PUT("/:id", h.UpdateProperty)
	p.DELETE("/:id", h.DeleteProperty)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.Datasource]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	item, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "fonte de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.DatasourceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	var req dto.DatasourceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	ok, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "fonte de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "fonte de dados atualizada"})
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	ok, err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "fonte de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "fonte de dados excluída"})
}

func (h *Handler) Duplicate(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	item, err := h.service.Duplicate(c.Request.Context(), id)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "fonte de dados não encontrada"})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// Test responde 200 mesmo quando o acesso falha: o resultado do teste vai no corpo.
func (h *Handler) Test(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	result, err := h.service.Test(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if result == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "fonte de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) ListProperties(c *gin.Context) {
	datasourceID, err := strconv.Atoi(c.Query("datasource_id"))
	if err != nil || datasourceID <= 0 {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "datasource_id é obrigatório"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.ListProperties(c.Request.Context(), PropertyListParams{
		Page:         page,
		PageSize:     pageSize,
		DatasourceID: datasourceID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DatasourceProperty]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) GetProperty(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	item, err := h.service.GetProperty(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "propriedade não encontrada"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateProperty(c *gin.Context) {
	var req dto.DatasourcePropertyCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	item, err := h.service.CreateProperty(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateProperty(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	var req dto.DatasourcePropertyUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	ok, err := h.service.UpdateProperty(c.Request.Context(), id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "propriedade não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "propriedade atualizada"})
}

func (h *Handler) DeleteProperty(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}

	ok, err := h.service.DeleteProperty(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrPropriedadeDoModelo) {
			c.JSON(http.StatusConflict, dto.MessageResponse{Message: err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "propriedade não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "propriedade excluída"})
}

func (h *Handler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrFonteInexistente):
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: err.Error()})
	case isValidationError(err):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
	}
}

func isValidationError(err error) bool {
	return errors.Is(err, ErrNomeObrigatorio) ||
		errors.Is(err, ErrTipoInvalido) ||
		errors.Is(err, ErrPropriedadeObrigatoria) ||
		errors.Is(err, ErrPropriedadeDuplicada) ||
		errors.Is(err, ErrFonteEmUso)
}
