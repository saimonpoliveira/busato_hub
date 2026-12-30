package estoqueconsulta

import "errors"

var ErrViewAusente = errors.New("a view de saldo unificado não foi encontrada na base BI")
var ErrSemConexaoBI = errors.New("não foi possível consultar o estoque na base BI")
var ErrFiltroAlmox = errors.New("não foi possível aplicar o filtro de almoxarifado do usuário")
var ErrExportacaoProdutosAlmox = errors.New("informe um almoxarifado para exportar a visão produtos")
