package card

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

const (
	maxNameLen        = 200
	maxDescriptionLen = 500
	maxFieldLen       = 100
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.Card, int, error) {
	items, total, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		hydrateCard(&items[i])
	}
	return items, total, nil
}

func (s *Service) Get(ctx context.Context, id int) (*dto.Card, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil || item == nil {
		return item, err
	}
	hydrateCard(item)
	return item, nil
}

func (s *Service) Create(ctx context.Context, req dto.CardCreateRequest) (*dto.Card, error) {
	item, err := s.normalize(ctx, req, true)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.Create(ctx, item)
	if err != nil {
		return nil, err
	}
	hydrateCard(created)
	return created, nil
}

func (s *Service) Update(ctx context.Context, id int, req dto.CardUpdateRequest) (bool, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	item, err := s.normalize(ctx, dto.CardCreateRequest{
		Name:             req.Name,
		Description:      req.Description,
		Type:             req.Type,
		DataViewID:       req.DataViewID,
		ChartKind:        req.ChartKind,
		ChartAggregation: req.ChartAggregation,
		CategoryField:    req.CategoryField,
		ValueField:       req.ValueField,
		ValueFields:      req.ValueFields,
		Enabled:          req.Enabled,
	}, current.Enabled)
	if err != nil {
		return false, err
	}
	return s.repo.Update(ctx, id, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	return s.repo.Delete(ctx, id)
}

func (s *Service) normalize(ctx context.Context, req dto.CardCreateRequest, enabledDefault bool) (dto.Card, error) {
	item := dto.Card{
		Name:          strings.TrimSpace(req.Name),
		Description:   strings.TrimSpace(req.Description),
		DataViewID:    req.DataViewID,
		CategoryField: strings.TrimSpace(req.CategoryField),
		Enabled:       enabledDefault,
	}
	if req.Enabled != nil {
		item.Enabled = *req.Enabled
	}

	switch {
	case item.Name == "":
		return dto.Card{}, ErrNomeObrigatorio
	case len([]rune(item.Name)) > maxNameLen:
		return dto.Card{}, ErrNomeMuitoLongo
	case len([]rune(item.Description)) > maxDescriptionLen:
		return dto.Card{}, ErrDescricaoMuitoLonga
	case len([]rune(item.CategoryField)) > maxFieldLen:
		return dto.Card{}, ErrCampoGraficoLongo
	}

	normalized, ok := normalizeType(req.Type)
	if !ok {
		return dto.Card{}, ErrTipoInvalido
	}
	item.Type = normalized

	if item.Type == TypeChart {
		kind := strings.TrimSpace(req.ChartKind)
		if kind == "" {
			item.ChartKind = ChartBar
		} else {
			chartKind, ok := normalizeChartKind(kind)
			if !ok {
				return dto.Card{}, ErrGraficoInvalido
			}
			item.ChartKind = chartKind
		}

		aggregation := strings.TrimSpace(req.ChartAggregation)
		if aggregation == "" {
			item.ChartAggregation = AggSum
		} else {
			agg, ok := normalizeAggregation(aggregation)
			if !ok {
				return dto.Card{}, ErrAgregacaoInvalida
			}
			item.ChartAggregation = agg
		}

		fields, err := normalizeValueFields(req.ValueFields, req.ValueField)
		if err != nil {
			return dto.Card{}, err
		}
		item.ValueFields = fields
		prepareCardFields(&item)
	} else {
		item.ChartKind = ""
		item.ChartAggregation = ""
		item.CategoryField = ""
		item.ValueField = ""
		item.ValueFields = nil
		item.ValueFieldsRaw = ""
	}

	if item.DataViewID != nil {
		exists, err := s.repo.DataViewExists(ctx, *item.DataViewID)
		if err != nil {
			return dto.Card{}, err
		}
		if !exists {
			return dto.Card{}, ErrVisaoInexistente
		}
	}

	return item, nil
}
