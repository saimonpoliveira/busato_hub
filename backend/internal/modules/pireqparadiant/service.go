package pireqparadiant

import (
	"context"
	"errors"
	"fmt"
	"strings"

	mssql "github.com/microsoft/go-mssqldb"

	"github.com/busato/hub/backend/internal/dto"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.PIReqParAdiant, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, recnum int) (*dto.PIReqParAdiant, error) {
	return s.repo.Get(ctx, recnum)
}

func (s *Service) Create(ctx context.Context, req dto.PIReqParAdiantCreateRequest) (*dto.PIReqParAdiant, error) {
	req.PCadReqCod = strings.TrimSpace(req.PCadReqCod)
	if err := s.validateParcela(ctx, req.PCadReqCod, req.Parcela); err != nil {
		return nil, err
	}
	if err := s.validateAdiantValorVinculado(ctx, req.PCadReqCod, req.Parcela, req.AdiantValorVinculado); err != nil {
		return nil, err
	}
	if err := s.validateAdiantamentoLimite(ctx, strings.TrimSpace(req.AdiantPesCodigo), strings.TrimSpace(req.AdiantDprDocum), req.AdiantValorVinculado, nil); err != nil {
		return nil, err
	}
	if err := validateAdiantDescontoVinculado(req.AdiantValorVinculado, req.AdiantDescontoVinculado); err != nil {
		return nil, err
	}
	if err := s.validateAdiantamentoDescontoLimite(ctx, strings.TrimSpace(req.AdiantPesCodigo), strings.TrimSpace(req.AdiantDprDocum), req.AdiantDescontoVinculado, nil); err != nil {
		return nil, err
	}

	item, err := s.repo.Create(ctx, req)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicado
		}
		return nil, err
	}
	return item, nil
}

func (s *Service) Update(ctx context.Context, recnum int, req dto.PIReqParAdiantUpdateRequest) (bool, error) {
	current, err := s.repo.Get(ctx, recnum)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}

	if err := s.validateParcela(ctx, current.PCadReqCod, req.Parcela); err != nil {
		return false, err
	}
	if err := s.validateAdiantValorVinculado(ctx, current.PCadReqCod, req.Parcela, req.AdiantValorVinculado); err != nil {
		return false, err
	}
	if err := s.validateAdiantamentoLimite(ctx, strings.TrimSpace(req.AdiantPesCodigo), strings.TrimSpace(req.AdiantDprDocum), req.AdiantValorVinculado, &recnum); err != nil {
		return false, err
	}
	if err := validateAdiantDescontoVinculado(req.AdiantValorVinculado, req.AdiantDescontoVinculado); err != nil {
		return false, err
	}
	if err := s.validateAdiantamentoDescontoLimite(ctx, strings.TrimSpace(req.AdiantPesCodigo), strings.TrimSpace(req.AdiantDprDocum), req.AdiantDescontoVinculado, &recnum); err != nil {
		return false, err
	}

	ok, err := s.repo.Update(ctx, recnum, req)
	if err != nil {
		if isUniqueViolation(err) {
			return false, ErrDuplicado
		}
		return false, err
	}
	return ok, nil
}

func (s *Service) Delete(ctx context.Context, recnum int) (bool, error) {
	return s.repo.Delete(ctx, recnum)
}

func (s *Service) validateParcela(ctx context.Context, pcadreqCod string, parcela int) error {
	exists, err := s.repo.ParcelaExists(ctx, pcadreqCod, parcela)
	if err != nil {
		return err
	}
	if !exists {
		return ErrParcelaInvalida
	}
	return nil
}

func (s *Service) validateAdiantValorVinculado(ctx context.Context, pcadreqCod string, parcela int, adiantValorVinculado float64) error {
	parcelaValor, found, err := s.repo.GetParcelaValor(ctx, pcadreqCod, parcela)
	if err != nil {
		return err
	}
	if !found {
		return ErrParcelaInvalida
	}
	if adiantValorVinculado > parcelaValor {
		return ErrVlrVinculadoExcedeParcela
	}
	return nil
}

func (s *Service) validateAdiantamentoLimite(
	ctx context.Context,
	adiantPesCodigo string,
	adiantDprDocum string,
	adiantValorVinculado float64,
	excludeRecnum *int,
) error {
	// Só valida quando o adiantamento está informado.
	if strings.TrimSpace(adiantPesCodigo) == "" || strings.TrimSpace(adiantDprDocum) == "" {
		return nil
	}

	vlrPagto, found, err := s.repo.GetAdiantamentoVlrPagto(ctx, adiantPesCodigo, adiantDprDocum)
	if err != nil {
		return err
	}
	// Se não achou no FPAGREC, deixa o DB/fluxo normal acusar; aqui não bloqueia.
	if !found {
		return nil
	}

	sumAtual, err := s.repo.SumVinculadoByAdiantamento(ctx, adiantPesCodigo, adiantDprDocum, excludeRecnum)
	if err != nil {
		return err
	}

	if sumAtual+adiantValorVinculado > vlrPagto {
		return ErrVlrVinculadoExcedePagto
	}
	return nil
}

func validateAdiantDescontoVinculado(adiantValorVinculado, adiantDescontoVinculado float64) error {
	if adiantDescontoVinculado > adiantValorVinculado {
		return ErrDescontoVinculadoExcedeValor
	}
	return nil
}

func (s *Service) validateAdiantamentoDescontoLimite(
	ctx context.Context,
	adiantPesCodigo string,
	adiantDprDocum string,
	adiantDescontoVinculado float64,
	excludeRecnum *int,
) error {
	if strings.TrimSpace(adiantPesCodigo) == "" || strings.TrimSpace(adiantDprDocum) == "" {
		return nil
	}
	if adiantDescontoVinculado <= 0 {
		return nil
	}

	descontoTotal, found, err := s.repo.GetAdiantamentoDescontoTotal(ctx, adiantPesCodigo, adiantDprDocum)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	sumAtual, err := s.repo.SumDescontoVinculadoByAdiantamento(ctx, adiantPesCodigo, adiantDprDocum, excludeRecnum)
	if err != nil {
		return err
	}

	if exceedsDescontoAdiantamentoLimite(sumAtual, adiantDescontoVinculado, descontoTotal) {
		return ErrDescontoVinculadoExcedeAdiantamento
	}
	return nil
}

func exceedsDescontoAdiantamentoLimite(sumAtual, adiantDescontoVinculado, descontoTotal float64) bool {
	return sumAtual+adiantDescontoVinculado > descontoTotal
}

func isUniqueViolation(err error) bool {
	var mssqlErr mssql.Error
	if errors.As(err, &mssqlErr) {
		return mssqlErr.Number == 2601 || mssqlErr.Number == 2627
	}
	return false
}

func serviceErrorMessage(err error) string {
	switch {
	case errors.Is(err, ErrParcelaInvalida):
		return ErrParcelaInvalida.Error()
	case errors.Is(err, ErrDuplicado):
		return ErrDuplicado.Error()
	case errors.Is(err, ErrVlrVinculadoExcedeParcela):
		return ErrVlrVinculadoExcedeParcela.Error()
	case errors.Is(err, ErrVlrVinculadoExcedePagto):
		return ErrVlrVinculadoExcedePagto.Error()
	case errors.Is(err, ErrDescontoVinculadoExcedeValor):
		return ErrDescontoVinculadoExcedeValor.Error()
	case errors.Is(err, ErrDescontoVinculadoExcedeAdiantamento):
		return ErrDescontoVinculadoExcedeAdiantamento.Error()
	default:
		return fmt.Sprintf("%v", err)
	}
}
