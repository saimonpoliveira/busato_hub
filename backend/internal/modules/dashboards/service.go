package dashboards

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

const (
	maxNameLen        = 200
	maxDescriptionLen = 500
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.DashboardBoard, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, id int) (*dto.DashboardBoard, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.DashboardBoardCreateRequest) (*dto.DashboardBoard, error) {
	item, err := normalizeBoard(req.Name, req.Description, req.Enabled, true)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, item)
}

func (s *Service) Update(ctx context.Context, id int, req dto.DashboardBoardUpdateRequest) (bool, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	item, err := normalizeBoard(req.Name, req.Description, req.Enabled, current.Enabled)
	if err != nil {
		return false, err
	}
	return s.repo.Update(ctx, id, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	return s.repo.Delete(ctx, id)
}

func normalizeBoard(name, description string, enabled *bool, enabledDefault bool) (dto.DashboardBoard, error) {
	item := dto.DashboardBoard{
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		Enabled:     enabledDefault,
	}
	if enabled != nil {
		item.Enabled = *enabled
	}

	switch {
	case item.Name == "":
		return dto.DashboardBoard{}, ErrNomeObrigatorio
	case len([]rune(item.Name)) > maxNameLen:
		return dto.DashboardBoard{}, ErrNomeMuitoLongo
	case len([]rune(item.Description)) > maxDescriptionLen:
		return dto.DashboardBoard{}, ErrDescricaoMuitoLonga
	}
	return item, nil
}

func (s *Service) GetView(ctx context.Context, id int) (*dto.DashboardView, error) {
	return s.repo.GetView(ctx, id)
}

func (s *Service) ListWidgets(ctx context.Context, params WidgetListParams) ([]dto.Widget, int, error) {
	return s.repo.ListWidgets(ctx, params)
}

func (s *Service) GetWidget(ctx context.Context, id int) (*dto.Widget, error) {
	return s.repo.GetWidget(ctx, id)
}

func (s *Service) CreateWidget(ctx context.Context, req dto.WidgetCreateRequest) (*dto.Widget, error) {
	parent, err := s.repo.Get(ctx, req.DashboardID)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, ErrDashboardInexistente
	}

	item, err := s.normalizeWidget(ctx, dto.WidgetUpdateRequest{
		CardID:  req.CardID,
		Title:   req.Title,
		Ordinal: req.Ordinal,
		Col:     req.Col,
		Row:     req.Row,
		ColSpan: req.ColSpan,
		RowSpan: req.RowSpan,
		Enabled: req.Enabled,
	}, true)
	if err != nil {
		return nil, err
	}
	item.DashboardID = req.DashboardID

	if item.Ordinal < 1 {
		next, err := s.repo.NextWidgetOrdinal(ctx, req.DashboardID)
		if err != nil {
			return nil, err
		}
		item.Ordinal = next
	}
	if item.ColSpan < 1 {
		item.ColSpan = 1
	}
	if item.RowSpan < 1 {
		item.RowSpan = 1
	}

	return s.repo.CreateWidget(ctx, item)
}

func (s *Service) UpdateWidget(ctx context.Context, id int, req dto.WidgetUpdateRequest) (bool, error) {
	current, err := s.repo.GetWidget(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	item, err := s.normalizeWidget(ctx, req, current.Enabled)
	if err != nil {
		return false, err
	}
	item.DashboardID = current.DashboardID
	if item.Ordinal < 1 {
		item.Ordinal = current.Ordinal
	}
	if item.ColSpan < 1 {
		item.ColSpan = current.ColSpan
	}
	if item.RowSpan < 1 {
		item.RowSpan = current.RowSpan
	}

	return s.repo.UpdateWidget(ctx, id, item)
}

func (s *Service) DeleteWidget(ctx context.Context, id int) (bool, error) {
	return s.repo.DeleteWidget(ctx, id)
}

func (s *Service) normalizeWidget(
	ctx context.Context,
	req dto.WidgetUpdateRequest,
	enabledDefault bool,
) (dto.Widget, error) {
	item := dto.Widget{
		CardID:  req.CardID,
		Title:   strings.TrimSpace(req.Title),
		Ordinal: req.Ordinal,
		Col:     req.Col,
		Row:     req.Row,
		ColSpan: req.ColSpan,
		RowSpan: req.RowSpan,
		Enabled: enabledDefault,
	}
	if req.Enabled != nil {
		item.Enabled = *req.Enabled
	}

	if item.CardID <= 0 {
		return dto.Widget{}, ErrCardObrigatorio
	}
	if len([]rune(item.Title)) > maxNameLen {
		return dto.Widget{}, ErrTituloMuitoLongo
	}
	if item.Col < 0 || item.Row < 0 {
		return dto.Widget{}, ErrPosicaoInvalida
	}
	if item.ColSpan < 0 || item.RowSpan < 0 {
		return dto.Widget{}, ErrSpanInvalido
	}

	exists, err := s.repo.CardExists(ctx, item.CardID)
	if err != nil {
		return dto.Widget{}, err
	}
	if !exists {
		return dto.Widget{}, ErrCardInexistente
	}

	return item, nil
}
