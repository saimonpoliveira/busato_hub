package fpagrec

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListAdiantamentos(
	ctx context.Context,
	pesCodigo string,
	page, pageSize int,
	search string,
) ([]dto.FPagRecAdiantamento, int, error) {
	return s.repo.ListAdiantamentos(ctx, strings.TrimSpace(pesCodigo), page, pageSize, search)
}

func (s *Service) GetAdiantamento(ctx context.Context, pesCodigo, dprDocum string) (*dto.FPagRecAdiantamento, error) {
	return s.repo.GetAdiantamento(ctx, strings.TrimSpace(pesCodigo), strings.TrimSpace(dprDocum))
}
