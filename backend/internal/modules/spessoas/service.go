package spessoas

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

func (s *Service) List(ctx context.Context, page, pageSize int, search string, comAdiantamento bool) ([]dto.SPessoas, int, error) {
	return s.repo.List(ctx, page, pageSize, search, comAdiantamento)
}

func (s *Service) Get(ctx context.Context, cod string, comAdiantamento bool) (*dto.SPessoas, error) {
	return s.repo.Get(ctx, cod, comAdiantamento)
}
