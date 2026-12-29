package sproduto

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

func (s *Service) List(ctx context.Context, page, pageSize int, search string) ([]dto.SProduto, int, error) {
	return s.repo.List(ctx, page, pageSize, search)
}

func (s *Service) Get(ctx context.Context, cod string) (*dto.SProduto, error) {
	return s.repo.Get(ctx, cod)
}
