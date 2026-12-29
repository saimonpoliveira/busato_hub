package pireqpar

import (
	"context"

	"github.com/busato/hub/backend/internal/apperrors"
	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.PIReqPar, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, cod string, parcela int) (*dto.PIReqPar, error) {
	return s.repo.Get(ctx, cod, parcela)
}

func (s *Service) Create(ctx context.Context, req dto.PIReqParCreateRequest) error {
	return s.repo.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, cod string, parcela int, req dto.PIReqParUpdateRequest) (bool, error) {
	if err := s.ensureParcelaEditable(ctx, cod, parcela); err != nil {
		return false, err
	}
	return s.repo.Update(ctx, cod, parcela, req)
}

func (s *Service) Delete(ctx context.Context, cod string, parcela int) (bool, error) {
	if err := s.ensureParcelaDeletable(ctx, cod, parcela); err != nil {
		return false, err
	}
	return s.repo.Delete(ctx, cod, parcela)
}

func (s *Service) SumValorVinculado(ctx context.Context, pcadreqCod string) (float64, error) {
	return s.repo.SumValorVinculado(ctx, pcadreqCod)
}

func (s *Service) ensureParcelaDeletable(ctx context.Context, cod string, parcela int) error {
	item, err := s.repo.Get(ctx, cod, parcela)
	if err != nil {
		return err
	}
	if item == nil {
		return nil
	}
	if parcelaHasValorVinculado(item) {
		return apperrors.NewOperationBlocked(BlockedDeleteParcelaVinculadaMessage)
	}
	return nil
}

func (s *Service) ensureParcelaEditable(ctx context.Context, cod string, parcela int) error {
	item, err := s.repo.Get(ctx, cod, parcela)
	if err != nil {
		return err
	}
	if item == nil {
		return nil
	}
	if parcelaHasValorVinculado(item) {
		return apperrors.NewOperationBlocked(BlockedUpdateParcelaVinculadaMessage)
	}
	return nil
}

func parcelaHasValorVinculado(item *dto.PIReqPar) bool {
	return item.ValorVinculado != nil && *item.ValorVinculado > 0
}
