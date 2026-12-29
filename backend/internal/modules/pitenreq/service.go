package pitenreq

import (
	"context"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.PItenReq, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, cod string, seq int) (*dto.PItenReq, error) {
	return s.repo.Get(ctx, cod, seq)
}

func (s *Service) Create(ctx context.Context, req dto.PItenReqCreateRequest) error {
	return s.repo.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, cod string, seq int, req dto.PItenReqUpdateRequest) (bool, error) {
	return s.repo.Update(ctx, cod, seq, req)
}

func (s *Service) Delete(ctx context.Context, cod string, seq int) (bool, error) {
	return s.repo.Delete(ctx, cod, seq)
}
