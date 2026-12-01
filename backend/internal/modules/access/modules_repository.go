package access

import (
	"context"
	"fmt"

	"github.com/busato/hub/backend/internal/dto"
)

type moduleScreenRow struct {
	ModuleID   int    `db:"module_id"`
	ModuleCode string `db:"module_code"`
	ModuleNome string `db:"module_nome"`
	ScreenID   int    `db:"screen_id"`
	ScreenCode string `db:"screen_code"`
	ScreenNome string `db:"screen_nome"`
}

func (r *Repository) ListModules(ctx context.Context) ([]dto.AppModule, error) {
	var rows []moduleScreenRow
	query := `
		SELECT
			m.id AS module_id,
			m.code AS module_code,
			m.nome AS module_nome,
			s.id AS screen_id,
			s.code AS screen_code,
			s.nome AS screen_nome
		FROM app_modules m
		INNER JOIN app_module_screens ms ON ms.module_id = m.id
		INNER JOIN app_screens s ON s.id = ms.screen_id
		ORDER BY m.sort_order, m.id, ms.sort_order, s.id
	`
	if err := r.db.SelectContext(ctx, &rows, query); err != nil {
		return nil, fmt.Errorf("listar módulos: %w", err)
	}

	modules := make([]dto.AppModule, 0)
	index := make(map[int]int)
	for _, row := range rows {
		pos, ok := index[row.ModuleID]
		if !ok {
			modules = append(modules, dto.AppModule{
				ID:      row.ModuleID,
				Code:    row.ModuleCode,
				Nome:    row.ModuleNome,
				Screens: []dto.AppModuleScreen{},
			})
			pos = len(modules) - 1
			index[row.ModuleID] = pos
		}
		modules[pos].Screens = append(modules[pos].Screens, dto.AppModuleScreen{
			ID:   row.ScreenID,
			Code: row.ScreenCode,
			Nome: row.ScreenNome,
		})
	}
	return modules, nil
}
