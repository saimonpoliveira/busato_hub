package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

type appModuleSeed struct {
	id        int
	code      string
	nome      string
	sortOrder int
	screens   []appModuleScreenSeed
}

type appModuleScreenSeed struct {
	code      string
	sortOrder int
}

var appModuleSeeds = []appModuleSeed{
	{
		id:        5,
		code:      "principal",
		nome:      "Principal",
		sortOrder: 0,
		screens: []appModuleScreenSeed{
			{code: "/", sortOrder: 1},
			{code: "/dashboards", sortOrder: 2},
		},
	},
	{
		id:        1,
		code:      "compras",
		nome:      "Compras",
		sortOrder: 1,
		screens: []appModuleScreenSeed{
			{code: "/erp/requisicao", sortOrder: 1},
			{code: "/erp/requisicao_beta", sortOrder: 2},
			{code: "/erp/requisicao_ajuste_financeiro", sortOrder: 3},
		},
	},
	{
		id:        2,
		code:      "configuracoes",
		nome:      "Configurações",
		sortOrder: 2,
		screens: []appModuleScreenSeed{
			{code: "/configuracoes", sortOrder: 1},
			{code: "/configuracoes/usuarios-erp", sortOrder: 2},
			{code: "/configuracoes/scripts", sortOrder: 3},
			{code: "/configuracoes/fontes-dados", sortOrder: 4},
			{code: "/configuracoes/consultas-sql", sortOrder: 5},
			{code: "/configuracoes/visoes-dados", sortOrder: 6},
			{code: "/configuracoes/cards", sortOrder: 7},
			{code: "/configuracoes/dashboards", sortOrder: 8},
		},
	},
	{
		id:        3,
		code:      "monitor-dfe",
		nome:      "Monitor DF-e",
		sortOrder: 3,
		screens: []appModuleScreenSeed{
			{code: "/monitor-dfe/consulta", sortOrder: 1},
			{code: "/monitor-dfe/empresas", sortOrder: 2},
			{code: "/monitor-dfe/certificados", sortOrder: 3},
		},
	},
	{
		id:        4,
		code:      "estoque",
		nome:      "Estoque",
		sortOrder: 4,
		screens: []appModuleScreenSeed{
			{code: "/estoque/consulta-multi-empresa", sortOrder: 1},
		},
	},
}

func seedAppModules(db *sqlx.DB) error {
	for _, module := range appModuleSeeds {
		if _, err := db.Exec(`
			INSERT INTO app_modules (id, code, nome, sort_order)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				code = excluded.code,
				nome = excluded.nome,
				sort_order = excluded.sort_order
		`, module.id, module.code, module.nome, module.sortOrder); err != nil {
			return fmt.Errorf("semear módulo %q: %w", module.code, err)
		}

		for _, screen := range module.screens {
			result, err := db.Exec(`
				INSERT INTO app_module_screens (module_id, screen_id, sort_order)
				SELECT ?, id, ?
				FROM app_screens
				WHERE code = ?
				ON CONFLICT(module_id, screen_id) DO UPDATE SET
					sort_order = excluded.sort_order
			`, module.id, screen.sortOrder, screen.code)
			if err != nil {
				return fmt.Errorf("vincular tela %q ao módulo %q: %w", screen.code, module.code, err)
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("confirmar vínculo da tela %q: %w", screen.code, err)
			}
			if affected == 0 {
				return fmt.Errorf("tela %q não encontrada para o módulo %q", screen.code, module.code)
			}
		}
	}
	return nil
}
