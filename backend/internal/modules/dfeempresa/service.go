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

type FonteTipo interface {
	TipoFonte(ctx context.Context, id int) (string, bool, error)
}

type Service struct {
	repo   *Repository
	fontes FonteTipo
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ComFontes(fontes FonteTipo) *Service {
	s.fontes = fontes
	return s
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
	if err := s.validarBase(ctx, item.DatasourceID); err != nil {
		return nil, err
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
	if err := s.validarBase(ctx, item.DatasourceID); err != nil {
		return false, err
	}
	return s.repo.Update(ctx, item)
}

func (s *Service) Delete(ctx context.Context, id int) (bool, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return false, err
	}
	if current == nil {
		return false, nil
	}
	if current.Tipo == TipoCondominio {
		count, err := s.repo.CountProdutores(ctx, id)
		if err != nil {
			return false, err
		}
		if count > 0 {
			return false, ErrCondominioComProdutores
		}
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) ListProdutores(ctx context.Context, empresaID int) ([]dto.DfeProdutor, error) {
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
	return s.repo.ListProdutores(ctx, empresaID)
}

func (s *Service) CreateProdutor(ctx context.Context, empresaID int, req dto.DfeProdutorWriteRequest) (*dto.DfeProdutor, error) {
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
	item, err := normalizeProdutor(req)
	if err != nil {
		return nil, err
	}
	item.EmpresaID = empresaID
	duplicated, err := s.repo.ProdutorDocumentoExists(ctx, empresaID, item.Documento, 0)
	if err != nil {
		return nil, err
	}
	if duplicated {
		return nil, ErrProdutorDuplicado
	}
	return s.repo.CreateProdutor(ctx, item)
}

func (s *Service) UpdateProdutor(ctx context.Context, empresaID, id int, req dto.DfeProdutorWriteRequest) (*dto.DfeProdutor, error) {
	current, err := s.repo.GetProdutor(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil || current.EmpresaID != empresaID {
		return nil, ErrProdutorNaoEncontrado
	}
	item, err := normalizeProdutor(req)
	if err != nil {
		return nil, err
	}
	item.ID = id
	item.EmpresaID = empresaID
	duplicated, err := s.repo.ProdutorDocumentoExists(ctx, empresaID, item.Documento, id)
	if err != nil {
		return nil, err
	}
	if duplicated {
		return nil, ErrProdutorDuplicado
	}
	if err := s.repo.UpdateProdutor(ctx, item); err != nil {
		return nil, err
	}
	return s.repo.GetProdutor(ctx, id)
}

func (s *Service) DeleteProdutor(ctx context.Context, empresaID, id int) error {
	current, err := s.repo.GetProdutor(ctx, id)
	if err != nil {
		return err
	}
	if current == nil || current.EmpresaID != empresaID {
		return ErrProdutorNaoEncontrado
	}
	return s.repo.DeleteProdutor(ctx, id)
}

func normalizeProdutor(req dto.DfeProdutorWriteRequest) (dto.DfeProdutor, error) {
	item := dto.DfeProdutor{
		Nome:              strings.TrimSpace(req.Nome),
		InscricaoEstadual: strings.TrimSpace(req.InscricaoEstadual),
		Ativo:             req.Ativo,
	}
	if item.Nome == "" {
		return dto.DfeProdutor{}, ErrProdutorNome
	}
	if item.InscricaoEstadual == "" {
		return dto.DfeProdutor{}, ErrProdutorIE
	}
	tipo, digitos, err := documento.Classificar(req.Documento)
	if err != nil {
		return dto.DfeProdutor{}, ErrProdutorDocumento
	}
	item.Documento = digitos
	item.TipoDocumento = tipo
	return item, nil
}

func normalize(req dto.DfeEmpresaWriteRequest) (dto.DfeEmpresa, error) {
	item := dto.DfeEmpresa{
		Tipo:              strings.TrimSpace(req.Tipo),
		Nome:              strings.TrimSpace(req.Nome),
		NomeFantasia:      strings.TrimSpace(req.NomeFantasia),
		UF:                strings.ToUpper(strings.TrimSpace(req.UF)),
		InscricaoEstadual: strings.TrimSpace(req.InscricaoEstadual),
		Ativo:             req.Ativo,
		DatasourceID:      baseInformada(req.DatasourceID),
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

func baseInformada(id *int) *int {
	if id == nil || *id <= 0 {
		return nil
	}
	valor := *id
	return &valor
}

func (s *Service) validarBase(ctx context.Context, id *int) error {
	if id == nil {
		return nil
	}
	if s.fontes == nil {
		return ErrBaseInvalida
	}
	tipo, found, err := s.fontes.TipoFonte(ctx, *id)
	if err != nil {
		return err
	}
	if !found || tipo != "sqlserver" {
		return ErrBaseInvalida
	}
	return nil
}
