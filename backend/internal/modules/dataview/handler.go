package dataview

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/busato/hub/backend/internal/modules/sqlquery"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/dataviews")
	g.GET("", h.List)
	g.POST("/:id/execute", h.Execute)
	g.GET("/:id", h.Get)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)

	s := rg.Group("/dataview-steps")
	s.GET("", h.ListSteps)
	s.GET("/:id", h.GetStep)
	s.POST("", h.CreateStep)
	s.PUT("/:id", h.UpdateStep)
	s.DELETE("/:id", h.DeleteStep)

	f := rg.Group("/dataview-step-fields")
	f.GET("", h.ListFields)
	f.GET("/:id", h.GetField)
	f.POST("", h.CreateField)
	f.PUT("/:id", h.UpdateField)
	f.DELETE("/:id", h.DeleteField)

	cond := rg.Group("/dataview-step-conditions")
	cond.GET("", h.ListConditions)
	cond.GET("/:id", h.GetCondition)
	cond.POST("", h.CreateCondition)
	cond.PUT("/:id", h.UpdateCondition)
	cond.DELETE("/:id", h.DeleteCondition)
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

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DataView]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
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
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "visão de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) Execute(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.DataViewExecuteRequest
	// Corpo vazio é válido: usa o limite padrão do executor de consultas.
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
			return
		}
	}

	result, err := h.service.Execute(c.Request.Context(), id, req.MaxRows)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.DataViewCreateRequest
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
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.DataViewUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	updated, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "visão de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "visão de dados atualizada"})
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
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "visão de dados não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "visão de dados excluída"})
}

func (h *Handler) ListSteps(c *gin.Context) {
	dataviewID, err := strconv.Atoi(c.Query("dataview_id"))
	if err != nil || dataviewID <= 0 {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "dataview_id é obrigatório"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	items, total, err := h.service.ListSteps(c.Request.Context(), StepListParams{
		Page:       page,
		PageSize:   pageSize,
		DataViewID: dataviewID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DataViewStep]{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func (h *Handler) GetStep(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	item, err := h.service.GetStep(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "etapa não encontrada"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateStep(c *gin.Context) {
	var req dto.DataViewStepCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	item, err := h.service.CreateStep(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateStep(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.DataViewStepUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	updated, err := h.service.UpdateStep(c.Request.Context(), id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "etapa não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "etapa atualizada"})
}

func (h *Handler) DeleteStep(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	removed, err := h.service.DeleteStep(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !removed {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "etapa não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "etapa excluída"})
}

func (h *Handler) ListFields(c *gin.Context) {
	params, ok := parseStepChildParams(c)
	if !ok {
		return
	}

	items, total, err := h.service.ListFields(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DataViewStepField]{
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	})
}

func (h *Handler) GetField(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	item, err := h.service.GetField(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "coluna não encontrada"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateField(c *gin.Context) {
	var req dto.DataViewStepFieldCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	item, err := h.service.CreateField(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateField(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.DataViewStepFieldUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	updated, err := h.service.UpdateField(c.Request.Context(), id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "coluna não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "coluna atualizada"})
}

func (h *Handler) DeleteField(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	removed, err := h.service.DeleteField(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !removed {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "coluna não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "coluna excluída"})
}

func (h *Handler) ListConditions(c *gin.Context) {
	params, ok := parseStepChildParams(c)
	if !ok {
		return
	}

	items, total, err := h.service.ListConditions(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.PaginatedResponse[dto.DataViewStepCondition]{
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	})
}

func (h *Handler) GetCondition(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	item, err := h.service.GetCondition(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if item == nil {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "condição não encontrada"})
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateCondition(c *gin.Context) {
	var req dto.DataViewStepConditionCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	item, err := h.service.CreateCondition(c.Request.Context(), req)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateCondition(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.DataViewStepConditionUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	updated, err := h.service.UpdateCondition(c.Request.Context(), id, req)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "condição não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "condição atualizada"})
}

func (h *Handler) DeleteCondition(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	removed, err := h.service.DeleteCondition(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}
	if !removed {
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: "condição não encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "condição excluída"})
}

func parseStepChildParams(c *gin.Context) (StepChildListParams, bool) {
	stepID, err := strconv.Atoi(c.Query("step_id"))
	if err != nil || stepID <= 0 {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "step_id é obrigatório"})
		return StepChildListParams{}, false
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	return StepChildListParams{Page: page, PageSize: pageSize, StepID: stepID}, true
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "id inválido"})
		return 0, false
	}
	return id, true
}

func (h *Handler) respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrVisaoInexistente),
		errors.Is(err, ErrEtapaInexistente),
		errors.Is(err, datasource.ErrFonteInexistente):
		c.JSON(http.StatusNotFound, dto.MessageResponse{Message: err.Error()})
	case isValidationError(err),
		errors.Is(err, sqlquery.ErrSQLObrigatorio),
		errors.Is(err, sqlquery.ErrFonteNaoInformada),
		errors.Is(err, sqlquery.ErrConexao),
		errors.Is(err, sqlquery.ErrConsultaInvalida):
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
		ErrTipoInvalido,
		ErrFonteObrigatoria,
		ErrScriptObrigatorio,
		ErrEndpointObrigatorio,
		ErrMetodoInvalido,
		ErrFonteInexistente,
		ErrScriptInexistente,
		ErrExecucaoNaoSuportada,
		ErrScriptNaoSQL,
		ErrScriptVazio,
		ErrPipelineVazio,
		ErrPipelineSemResultado,
		ErrPipelineSaidaObrigatoria,
		ErrPipelineConjuntoInexistente,
		ErrPipelineSemFonte,
		ErrPipelineEtapaNaoSuportada,
		ErrPipelineUnionColunas,
		ErrPipelineJoinSemChave,
		ErrPipelineJoinOperador,
		ErrPipelineJoinValor,
		ErrPipelineColunaInexistente,
		ErrPipelineExpressaoInvalida,
		ErrPipelineIdentificadorInvalido,
		ErrPipelineExtractSemColunas,
		ErrEtapaNomeObrigatorio,
		ErrEtapaNomeMuitoLongo,
		ErrEtapaTipoInvalido,
		ErrEtapaFonteObrigatoria,
		ErrEtapaScriptObrigatorio,
		ErrEtapaForaDePipeline,
		ErrEtapaTabelaObrigatoria,
		ErrEtapaEntradaObrigatoria,
		ErrEtapaDireitaObrigatoria,
		ErrEtapaJuncaoInvalida,
		ErrEtapaCombinacaoInvalida,
		ErrEtapaUniaoInvalida,
		ErrEtapaGravacaoInvalida,
		ErrEtapaJanelaInvalida,
		ErrEtapaSemColunas,
		ErrEtapaSemCondicoes,
		ErrColunaOrigemObrigatoria,
		ErrColunaTipoInvalido,
		ErrCondicaoCampoObrigatorio,
		ErrCondicaoOperadorInvalido,
		ErrCondicaoNaturezaInvalida,
		ErrCondicaoValorObrigatorio,
	} {
		if errors.Is(err, sentinel) {
			return true
		}
	}
	return false
}
