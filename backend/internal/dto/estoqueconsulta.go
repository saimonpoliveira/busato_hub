package dto

type EstoqueSaldo struct {
	CProdutos         string   `json:"cprodutos"`
	Descricao         string   `json:"descricao"`
	Grupo             string   `json:"grupo"`
	GrupoCodigo       string   `json:"grupo_codigo"`
	GrupoDescricao    string   `json:"grupo_descricao"`
	Subgrupo          string   `json:"subgrupo"`
	SubgrupoCodigo    string   `json:"subgrupo_codigo"`
	SubgrupoDescricao string   `json:"subgrupo_descricao"`
	Unidade           string   `json:"unidade"`
	Inativo           bool     `json:"inativo"`
	AmxCodigo         string   `json:"amx_codigo"`
	AlmoxDesc         string   `json:"almox_desc"`
	Sessao            string   `json:"sessao"`
	Prateleira        string   `json:"prateleira"`
	SaldoPSGA         *float64 `json:"saldo_psga"`
	SaldoFHO          *float64 `json:"saldo_fho"`
	SaldoTotal        *float64 `json:"saldo_total"`
	ValorPSGA         *float64 `json:"valor_psga"`
	ValorFHO          *float64 `json:"valor_fho"`
	ValorTotal        *float64 `json:"valor_total"`
}

type EstoqueGrupo struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

type EstoqueAlmox struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

type EstoqueSubgrupo struct {
	Grupo     string `json:"grupo"`
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}
