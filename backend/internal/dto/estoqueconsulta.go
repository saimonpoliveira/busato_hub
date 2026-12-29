package dto

type EstoqueSaldo struct {
	CProdutos  string   `json:"cprodutos"`
	Descricao  string   `json:"descricao"`
	Grupo      string   `json:"grupo"`
	Subgrupo   string   `json:"subgrupo"`
	Unidade    string   `json:"unidade"`
	Inativo    bool     `json:"inativo"`
	AmxCodigo  string   `json:"amx_codigo"`
	AlmoxDesc  string   `json:"almox_desc"`
	SaldoPSGA  *float64 `json:"saldo_psga"`
	SaldoFHO   *float64 `json:"saldo_fho"`
	SaldoTotal *float64 `json:"saldo_total"`
	ValorPSGA  *float64 `json:"valor_psga"`
	ValorFHO   *float64 `json:"valor_fho"`
	ValorTotal *float64 `json:"valor_total"`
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
