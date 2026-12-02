package dfeconsulta

import (
	"context"
	"fmt"

	"github.com/busato/hub/backend/internal/dto"
	"github.com/busato/hub/backend/internal/modules/datasource"
	"github.com/busato/hub/backend/internal/modules/dfeempresa"
)

type Connector interface {
	Connect(ctx context.Context, datasourceID int) (*datasource.Connection, error)
}

type Service struct {
	empresas *dfeempresa.Repository
	fontes   Connector
}

func NewService(empresas *dfeempresa.Repository, fontes Connector) *Service {
	return &Service{empresas: empresas, fontes: fontes}
}

func (s *Service) List(ctx context.Context, empresaID int, params ListParams) ([]dto.DfeNota, int, error) {
	empresa, err := s.empresas.Get(ctx, empresaID)
	if err != nil {
		return nil, 0, err
	}
	if empresa == nil {
		return nil, 0, dfeempresa.ErrEmpresaNaoEncontrada
	}
	if empresa.DatasourceID == nil {
		return nil, 0, ErrSemBase
	}

	conn, err := s.fontes.Connect(ctx, *empresa.DatasourceID)
	if err != nil {
		return nil, 0, err
	}
	defer conn.Close()

	items, total, err := listar(ctx, conn.DB, params)
	if err != nil {
		if tabelaAusente(err) {
			return nil, 0, ErrTabelaAusente
		}
		return nil, 0, fmt.Errorf("%s", conn.Redact(err.Error()))
	}
	return items, total, nil
}
