package pcadreq

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/database"
	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/pireqpar"
	"github.com/busato/hub/backend/internal/modules/pitenreq"
)

type ListParams struct {
	Page      int
	PageSize  int
	Search    string
	SkipCount bool
	AfterCod  string
	BeforeCod string
	LastPage  bool
}

type Service struct {
	repo         *Repository
	pitenreqRepo *pitenreq.Repository
	pireqparRepo *pireqpar.Repository
}

func NewService(
	repo *Repository,
	pitenreqRepo *pitenreq.Repository,
	pireqparRepo *pireqpar.Repository,
) *Service {
	return &Service{
		repo:         repo,
		pitenreqRepo: pitenreqRepo,
		pireqparRepo: pireqparRepo,
	}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.PCadReq, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, cod string) (*dto.PCadReq, error) {
	return s.repo.Get(ctx, cod)
}

func (s *Service) Create(ctx context.Context, req dto.PCadReqCreateRequest) error {
	return s.repo.Create(ctx, req)
}

func (s *Service) Update(ctx context.Context, cod string, req dto.PCadReqUpdateRequest) (bool, error) {
	cod = strings.TrimSpace(cod)
	if cod == "" {
		return false, ErrNotFound
	}

	current, err := s.repo.Get(ctx, cod)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, ErrNotFound
	}
	if StatusBlocksEdit(current.Status) {
		return false, NewDeleteBlocked(BlockedEditReadonlyStatusMessage)
	}

	return s.repo.Update(ctx, cod, req)
}

func (s *Service) Delete(ctx context.Context, cod string) (bool, error) {
	return s.repo.Delete(ctx, cod)
}

func (s *Service) DeleteCascade(ctx context.Context, cod string) error {
	cod = strings.TrimSpace(cod)
	if cod == "" {
		return ErrNotFound
	}

	db, err := database.FromContext(ctx)
	if err != nil {
		return err
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	blocked, err := s.pireqparRepo.CountBlockedByParent(ctx, tx, cod)
	if err != nil {
		return err
	}
	if blocked > 0 {
		return NewDeleteBlocked(DeleteBlockedParcelaVinculadaMessage)
	}

	if err := s.pireqparRepo.DeleteByParent(ctx, tx, cod); err != nil {
		return err
	}
	if err := s.pitenreqRepo.DeleteByParent(ctx, tx, cod); err != nil {
		return err
	}

	ok, err := s.repo.DeleteTx(ctx, tx, cod)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}

	return tx.Commit()
}
