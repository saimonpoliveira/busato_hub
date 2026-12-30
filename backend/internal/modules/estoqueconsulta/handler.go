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
	rg.GET("/estoque-consulta-multi/exportar", h.Exportar)
	rg.GET("/estoque-consulta-multi/detalhes", h.Detalhes)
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
		Saldos:        saldosConsultaQuery(c.Query("saldos"), c.Query("saldo")),
		Usuario:       usuarioID,
		Grupos:        codigosConsulta(c.Query("grupos")),
		Subgrupos:     codigosConsulta(c.Query("subgrupos")),
		Almoxarifados: codigosConsulta(c.Query("almoxarifados")),
		Visao:         visaoConsulta(c.Query("visao")),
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

func (h *Handler) Exportar(c *gin.Context) {
	usuario, _ := c.Get("userID")
	usuarioID, _ := usuario.(string)

	visao := visaoConsulta(c.Query("visao"))
	almoxarifados := codigosConsulta(c.Query("almoxarifados"))
	if err := validarExportacaoProdutos(visao, almoxarifados); err != nil {
		writeError(c, err)
		return
	}
	items, err := h.service.Export(c.Request.Context(), ListParams{
		Search:        c.Query("search"),
		Situacao:      situacaoConsulta(c.Query("situacao")),
		Saldos:        saldosConsultaQuery(c.Query("saldos"), c.Query("saldo")),
		Usuario:       usuarioID,
		Grupos:        codigosConsulta(c.Query("grupos")),
		Subgrupos:     codigosConsulta(c.Query("subgrupos")),
		Almoxarifados: almoxarifados,
		Visao:         visao,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	conteudo, err := planilhaEstoque(items, colunasExportacaoVisao(c.Query("colunas"), visao))
	if err != nil {
		writeError(c, err)
		return
	}
	nome := "estoque-multi-empresa.xlsx"
	if visao == "produtos" {
		nome = "estoque-produtos.xlsx"
	}
	c.Header("Content-Disposition", `attachment; filename="`+nome+`"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", conteudo)
}

func (h *Handler) Detalhes(c *gin.Context) {
	usuario, _ := c.Get("userID")
	usuarioID, _ := usuario.(string)
	produto := strings.TrimSpace(c.Query("produto"))
	if !codigoProdutoSeguro(produto) {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "produto inválido"})
		return
	}
	items, err := h.service.Detalhes(c.Request.Context(), usuarioID, produto)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) Almoxarifados(c *gin.Context) {
	usuario, _ := c.Get("userID")
	usuarioID, _ := usuario.(string)
	params := ListParams{
		Search:        c.Query("search"),
		Situacao:      situacaoConsulta(c.Query("situacao")),
		Saldos:        saldosConsultaQuery(c.Query("saldos"), c.Query("saldo")),
		Usuario:       usuarioID,
		Grupos:        codigosConsulta(c.Query("grupos")),
		Subgrupos:     codigosConsulta(c.Query("subgrupos")),
		Almoxarifados: codigosConsulta(c.Query("almoxarifados")),
		Visao:         "produtos",
	}
	var (
		items []dto.EstoqueAlmox
		err   error
	)
	if strings.TrimSpace(c.Query("relacionados")) == "1" {
		items, err = h.service.AlmoxarifadosRelacionados(c.Request.Context(), params)
	} else {
		items, err = h.service.Almoxarifados(c.Request.Context(), usuarioID)
	}
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) Grupos(c *gin.Context) {
	var (
		items []dto.EstoqueGrupo
		err   error
	)
	if strings.TrimSpace(c.Query("relacionados")) == "1" {
		usuario, _ := c.Get("userID")
		usuarioID, _ := usuario.(string)
		items, err = h.service.GruposRelacionados(c.Request.Context(), ListParams{
			Search:        c.Query("search"),
			Situacao:      situacaoConsulta(c.Query("situacao")),
			Saldos:        saldosConsultaQuery(c.Query("saldos"), c.Query("saldo")),
			Usuario:       usuarioID,
			Grupos:        codigosConsulta(c.Query("grupos")),
			Subgrupos:     codigosConsulta(c.Query("subgrupos")),
			Almoxarifados: codigosConsulta(c.Query("almoxarifados")),
			Visao:         "produtos",
		})
	} else {
		items, err = h.service.Grupos(c.Request.Context())
	}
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

func saldosConsultaQuery(saldos, saldo string) []string {
	valor := strings.TrimSpace(saldos)
	if valor == "" {
		valor = strings.TrimSpace(saldo)
	}
	if valor == "" {
		return nil
	}
	return strings.Split(valor, ",")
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
	case errors.Is(err, ErrViewAusente), errors.Is(err, ErrFiltroAlmox), errors.Is(err, ErrExportacaoProdutosAlmox):
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
	case errors.Is(err, ErrSemConexaoBI):
		c.JSON(http.StatusBadGateway, dto.MessageResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusBadGateway, dto.MessageResponse{Message: err.Error()})
	}
}
