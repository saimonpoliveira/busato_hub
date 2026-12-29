package stagingpireqpar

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
	g := rg.Group("/staging/pireqpar")
	g.POST("/load", h.Load)
	g.POST("/apply", h.Apply)
	g.GET("", h.List)
	g.POST("", h.Create)
	g.PUT("/:recnum", h.Update)
	g.DELETE("/:recnum", h.Delete)
}

func (h *Handler) Load(c *gin.Context) {
	userID := c.GetString("userID")

	var req dto.StagingPIReqParLoadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pcadreq_cod é obrigatório"})
		return
	}

	if err := h.service.Load(c.Request.Context(), userID, req.PCadReqCod); err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.MessageResponse{Message: "staging carregado"})
}

func (h *Handler) Apply(c *gin.Context) {
	userID := c.GetString("userID")

	var req dto.StagingPIReqParApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pcadreq_cod é obrigatório"})
		return
	}

	result, err := h.service.Apply(c.Request.Context(), userID, req.PCadReqCod)
	if err != nil {
		if errors.Is(err, ErrStagingApplyValidation) {
			msg := err.Error()
			prefix := ErrStagingApplyValidation.Error() + ": "
			if strings.HasPrefix(msg, prefix) {
				msg = strings.TrimPrefix(msg, prefix)
			}
			c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: msg})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) List(c *gin.Context) {
	userID := c.GetString("userID")
	pcadreqCod := c.Query("pcadreq_cod")
	if pcadreqCod == "" {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pcadreq_cod é obrigatório"})
		return
	}

	items, err := h.service.List(c.Request.Context(), userID, pcadreqCod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.StagingPIReqParListResponse{
		Items: items,
		Total: len(items),
	})
}

func (h *Handler) Create(c *gin.Context) {
	userID := c.GetString("userID")

	var req dto.StagingPIReqParCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "pcadreq_cod é obrigatório"})
		return
	}

	item, err := h.service.Create(c.Request.Context(), userID, req.PCadReqCod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.MessageResponse{Message: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *Handler) Update(c *gin.Context) {
	userID := c.GetString("userID")
	recnum, err := strconv.Atoi(c.Param("recnum"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "recnum inválido"})
		return
	}

	var req dto.StagingPIReqParUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: err.Error()})
		return
	}

	ok, err := h.service.Update(c.Request.Context(), userID, recnum, req)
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
	userID := c.GetString("userID")
	recnum, err := strconv.Atoi(c.Param("recnum"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.MessageResponse{Message: "recnum inválido"})
		return
	}

	ok, err := h.service.Delete(c.Request.Context(), userID, recnum)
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
