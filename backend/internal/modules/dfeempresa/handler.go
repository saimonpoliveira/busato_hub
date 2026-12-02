package dfeempresa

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
	g := rg.Group("/dfe-empresas")
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.GET("/:id/produtores", h.ListProdutores)
	g.POST("/:id/produtores", h.CreateProdutor)
	g.PUT("/:id/produtores/:produtorId", h.UpdateProdutor)
	g.DELETE("/:id/produtores/:produtorId", h.DeleteProdutor)
	g.GET("/:id/certificados", h.ListEmpresaVinculos)
	g.PUT("/:id/certificados", h.SetEmpresaVinculos)
	g.GET("/:id/produtores/:produtorId/certificados", h.ListProdutorVinculos)
	g.PUT("/:id/produtores/:produtorId/certificados", h.SetProdutorVinculos)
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
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DfeEmpresa]{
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
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "empresa não encontrada"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.DfeEmpresaWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		writeError(c, err)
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
	var req dto.DfeEmpresaWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	ok, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "empresa não encontrada"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "empresa atualizada"})
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return
	}
	ok, err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "empresa não encontrada"})
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "empresa excluída"})
}

func (h *Handler) ListProdutores(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	items, err := h.service.ListProdutores(c.Request.Context(), empresaID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DfeProdutor]{Items: items, Total: len(items)})
}

func (h *Handler) CreateProdutor(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.DfeProdutorWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	item, err := h.service.CreateProdutor(c.Request.Context(), empresaID, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateProdutor(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	produtorID, ok := pathID(c, "produtorId")
	if !ok {
		return
	}
	var req dto.DfeProdutorWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	item, err := h.service.UpdateProdutor(c.Request.Context(), empresaID, produtorID, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) DeleteProdutor(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	produtorID, ok := pathID(c, "produtorId")
	if !ok {
		return
	}
	if err := h.service.DeleteProdutor(c.Request.Context(), empresaID, produtorID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "produtor excluído"})
}

func (h *Handler) ListEmpresaVinculos(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	items, err := h.service.ListEmpresaVinculos(c.Request.Context(), empresaID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DfeVinculo]{Items: items, Total: len(items)})
}

func (h *Handler) SetEmpresaVinculos(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req dto.DfeVinculoWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	if err := h.service.SetEmpresaVinculos(c.Request.Context(), empresaID, req); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "certificados associados"})
}

func (h *Handler) ListProdutorVinculos(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	produtorID, ok := pathID(c, "produtorId")
	if !ok {
		return
	}
	items, err := h.service.ListProdutorVinculos(c.Request.Context(), empresaID, produtorID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DfeVinculo]{Items: items, Total: len(items)})
}

func (h *Handler) SetProdutorVinculos(c *gin.Context) {
	empresaID, ok := pathID(c, "id")
	if !ok {
		return
	}
	produtorID, ok := pathID(c, "produtorId")
	if !ok {
		return
	}
	var req dto.DfeVinculoWriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}
	if err := h.service.SetProdutorVinculos(c.Request.Context(), empresaID, produtorID, req); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MessageResponse{Message: "certificados associados"})
}

func pathID(c *gin.Context, name string) (int, bool) {
	id, err := strconv.Atoi(c.Param(name))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return 0, false
	}
	return id, true
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrEmpresaNaoEncontrada), errors.Is(err, ErrProdutorNaoEncontrado):
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: err.Error()})
	case isValidationError(err):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
	}
}
