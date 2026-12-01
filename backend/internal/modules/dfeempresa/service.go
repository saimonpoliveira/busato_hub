package dfeempresa

import (
	"context"
	"strings"

	"github.com/busato/hub/backend/internal/documento"
	"github.com/busato/hub/backend/internal/dto"
)

var ufs = map[string]bool{
	"AC": true, "AL": true, "AM": true, "AP": true, "BA": true, "CE": true, "DF": true,
	"ES": true, "GO": true, "MA": true, "MG": true, "MS": true, "MT": true, "PA": true,
	"PB": true, "PE": true, "PI": true, "PR": true, "RJ": true, "RN": true, "RO": true,
	"RR": true, "RS": true, "SC": true, "SE": true, "SP": true, "TO": true,
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params ListParams) ([]dto.DfeEmpresa, int, error) {
	return s.repo.List(ctx, params)
}

func (s *Service) Get(ctx context.Context, id int) (*dto.DfeEmpresa, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, req dto.DfeEmpresaWriteRequest) (*dto.DfeEmpresa, error) {
	item, err := normalize(req)
	if err != nil {
		return nil, err
	}
	duplicated, err := s.repo.CNPJExists(ctx, item.CNPJ, 0)
	if err != nil {
		return nil, err
	}
	if duplicated {
		return nil, ErrCNPJDuplicado
	}
	return s.repo.Create(ctx, item)
}

func (s *Service) Update(ctx context.Context, id int, req dto.DfeEmpresaWriteRequest) (bool, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	if req.Tipo != current.Tipo {
		return false, ErrTipoImutavel
	}
	item, err := normalize(req)
	if err != nil {
		return false, err
	}
	item.ID = id
	duplicated, err := s.repo.CNPJExists(ctx, item.CNPJ, id)
	if err != nil {
		return false, err
	}
	if duplicated {
		return false, ErrCNPJDuplicado
	}
	return s.repo.Update(ctx, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	return s.repo.Delete(ctx, id)
}

func normalize(req dto.DfeEmpresaWriteRequest) (dto.DfeEmpresa, error) {
	item := dto.DfeEmpresa{
		Tipo:              strings.TrimSpace(req.Tipo),
		Nome:              strings.TrimSpace(req.Nome),
		NomeFantasia:      strings.TrimSpace(req.NomeFantasia),
		UF:                strings.ToUpper(strings.TrimSpace(req.UF)),
		InscricaoEstadual: strings.TrimSpace(req.InscricaoEstadual),
		Ativo:             req.Ativo,
	}
	if item.Nome == "" {
		return dto.DfeEmpresa{}, ErrNomeObrigatorio
	}
	if !ufs[item.UF] {
		return dto.DfeEmpresa{}, ErrUFInvalida
	}

	switch item.Tipo {
	case TipoCNPJ:
		digitos, ok := documento.DigitosCNPJ(req.CNPJ)
		if !ok {
			return dto.DfeEmpresa{}, ErrCNPJInvalido
		}
		item.CNPJ = digitos
	case TipoCondominio:
		if strings.TrimSpace(req.CNPJ) != "" {
			return dto.DfeEmpresa{}, ErrCondominioCNPJ
		}
		item.CNPJ = ""
		item.NomeFantasia = ""
		item.InscricaoEstadual = ""
	default:
		return dto.DfeEmpresa{}, ErrTipoInvalido
	}
	return item, nil
}
