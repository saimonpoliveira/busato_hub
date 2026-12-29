package sqlquery

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/sql-query")
	g.POST("/execute", h.Execute)
	g.GET("/schema", h.Schema)
}

func (h *Handler) Execute(c *gin.Context) {
	var req dto.SQLQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	result, err := h.service.Execute(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) Schema(c *gin.Context) {
	datasourceID, err := strconv.Atoi(c.Query("datasource_id"))
	if err != nil || datasourceID <= 0 {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "datasource_id é obrigatório"})
		return
	}

	objects, err := h.service.ListSchemaObjects(c.Request.Context(), datasourceID)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, objects)
}

// respondError separa o que o usuário pode corrigir (400) do que não existe (404).
func (h *Handler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, datasource.ErrFonteInexistente):
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: err.Error()})
	case errors.Is(err, ErrSQLObrigatorio),
		errors.Is(err, ErrFonteNaoInformada),
		errors.Is(err, ErrConexao),
		errors.Is(err, ErrConsultaInvalida),
		errors.Is(err, ErrSchemaNaoSuportado):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
	}
}
