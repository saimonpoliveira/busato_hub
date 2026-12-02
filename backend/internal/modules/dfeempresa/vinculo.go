package dfeempresa

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/dto"
)

var tiposDFE = map[string]bool{"nfe": true, "nfse": true, "cte": true, "mdfe": true}
var ambientes = map[string]bool{"homologacao": true, "producao": true}

func (s *Service) ListEmpresaVinculos(ctx context.Context, empresaID int) ([]dto.DfeVinculo, error) {
	empresa, err := s.repo.Get(ctx, empresaID)
	if err != nil {
		return nil, err
	}
	if empresa == nil {
		return nil, ErrEmpresaNaoEncontrada
	}
	if empresa.Tipo != TipoCNPJ {
		return nil, ErrCondominioSemVinculo
	}
	return s.repo.ListEmpresaVinculos(ctx, empresaID)
}

func (s *Service) SetEmpresaVinculos(ctx context.Context, empresaID int, req dto.DfeVinculoWriteRequest) error {
	empresa, err := s.repo.Get(ctx, empresaID)
	if err != nil {
		return err
	}
	if empresa == nil {
		return ErrEmpresaNaoEncontrada
	}
	if empresa.Tipo != TipoCNPJ {
		return ErrCondominioSemVinculo
	}
	items, err := s.normalizeVinculos(ctx, req.Vinculos)
	if err != nil {
		return err
	}
	return s.repo.ReplaceEmpresaVinculos(ctx, empresaID, items)
}

func (s *Service) ListProdutorVinculos(ctx context.Context, empresaID, produtorID int) ([]dto.DfeVinculo, error) {
	if _, err := s.produtorDoCondominio(ctx, empresaID, produtorID); err != nil {
		return nil, err
	}
	return s.repo.ListProdutorVinculos(ctx, produtorID)
}

func (s *Service) SetProdutorVinculos(ctx context.Context, empresaID, produtorID int, req dto.DfeVinculoWriteRequest) error {
	if _, err := s.produtorDoCondominio(ctx, empresaID, produtorID); err != nil {
		return err
	}
	items, err := s.normalizeVinculos(ctx, req.Vinculos)
	if err != nil {
		return err
	}
	return s.repo.ReplaceProdutorVinculos(ctx, produtorID, items)
}

func (s *Service) produtorDoCondominio(ctx context.Context, empresaID, produtorID int) (*dto.DfeProdutor, error) {
	empresa, err := s.repo.Get(ctx, empresaID)
	if err != nil {
		return nil, err
	}
	if empresa == nil {
		return nil, ErrEmpresaNaoEncontrada
	}
	if empresa.Tipo != TipoCondominio {
		return nil, ErrProdutorSoCondominio
	}
	produtor, err := s.repo.GetProdutor(ctx, produtorID)
	if err != nil {
		return nil, err
	}
	if produtor == nil || produtor.EmpresaID != empresaID {
		return nil, ErrProdutorNaoEncontrado
	}
	return produtor, nil
}

func (s *Service) normalizeVinculos(ctx context.Context, items []dto.DfeVinculo) ([]dto.DfeVinculo, error) {
	seen := make(map[string]struct{}, len(items))
	out := make([]dto.DfeVinculo, 0, len(items))
	for _, item := range items {
		tipo := strings.TrimSpace(item.TipoDFE)
		ambiente := strings.TrimSpace(item.Ambiente)
		if !tiposDFE[tipo] || !ambientes[ambiente] {
			return nil, ErrVinculoInvalido
		}
		if item.CertificadoID <= 0 {
			return nil, ErrCertificadoInvalido
		}
		key := tipo + "|" + ambiente
		if _, exists := seen[key]; exists {
			return nil, ErrVinculoDuplicado
		}
		seen[key] = struct{}{}
		exists, err := s.repo.CertificateExists(ctx, item.CertificadoID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrCertificadoInvalido
		}
		out = append(out, dto.DfeVinculo{
			CertificadoID: item.CertificadoID,
			TipoDFE:       tipo,
			Ambiente:      ambiente,
		})
	}
	return out, nil
}
