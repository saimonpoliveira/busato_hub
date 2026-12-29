package estoqueconsulta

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
	rg.GET("/estoque-consulta-multi", h.List)
	rg.GET("/estoque-consulta-multi/grupos", h.Grupos)
	rg.GET("/estoque-consulta-multi/subgrupos", h.Subgrupos)
	rg.GET("/estoque-consulta-multi/almoxarifados", h.Almoxarifados)
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	usuario, _ := c.Get("userID")
	usuarioID, _ := usuario.(string)

	items, total, err := h.service.List(c.Request.Context(), ListParams{
		Page:          page,
		PageSize:      pageSize,
		Search:        c.Query("search"),
		Situacao:      situacaoConsulta(c.Query("situacao")),
		Saldo:         saldoConsulta(c.Query("saldo")),
		Usuario:       usuarioID,
		Grupos:        codigosConsulta(c.Query("grupos")),
		Subgrupos:     codigosConsulta(c.Query("subgrupos")),
		Almoxarifados: codigosConsulta(c.Query("almoxarifados")),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.EstoqueSaldo]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) Almoxarifados(c *gin.Context) {
	usuario, _ := c.Get("userID")
	usuarioID, _ := usuario.(string)
	items, err := h.service.Almoxarifados(c.Request.Context(), usuarioID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) Grupos(c *gin.Context) {
	items, err := h.service.Grupos(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) Subgrupos(c *gin.Context) {
	items, err := h.service.Subgrupos(c.Request.Context(), codigosConsulta(c.Query("grupos")))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func codigosConsulta(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	partes := strings.Split(value, ",")
	codigos := make([]string, 0, len(partes))
	for _, parte := range partes {
		parte = strings.TrimSpace(parte)
		if codigoGrupoSeguro(parte) {
			codigos = append(codigos, parte)
		}
	}
	return codigos
}

func saldoConsulta(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "com_saldo", "pf", "fho":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "todos"
	}
}

func situacaoConsulta(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "inativos":
		return "inativos"
	case "todos":
		return "todos"
	default:
		return "ativos"
	}
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrViewAusente), errors.Is(err, ErrFiltroAlmox):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	case errors.Is(err, ErrSemConexaoBI):
		c.JSON(http.StatusBadGateway, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusBadGateway, dto.MessageResponse{Message: err.Error()})
	}
}
