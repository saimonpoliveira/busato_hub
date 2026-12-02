package dto

type Datasource struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// DatasourceTestResult descreve a tentativa de acesso à fonte de dados. Uma falha de
// conexão vem com OK falso e HTTP 200: é resultado do teste, não erro da API.
type DatasourceTestResult struct {
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
	ElapsedMS int64  `json:"elapsed_ms"`
}

type DatasourceCreateRequest struct {
	Name string `json:"name" binding:"required,max=200"`
	Type string `json:"type" binding:"required"`
}

type DatasourceUpdateRequest struct {
	Name string `json:"name" binding:"required,max=200"`
	Type string `json:"type" binding:"required"`
}

// DatasourceProperty omite Value quando a propriedade está marcada como
// encrypted; nesse caso HasValue indica se existe um valor guardado.
// FromTemplate marca as propriedades criadas a partir de z_properties_datasource,
// que só aceitam alteração de valor e não podem ser excluídas.
type DatasourceProperty struct {
	ID           int     `json:"id"`
	DatasourceID int     `json:"datasource_id"`
	Property     string  `json:"property"`
	Value        *string `json:"value"`
	Encrypted    bool    `json:"encrypted"`
	HasValue     bool    `json:"has_value"`
	FromTemplate bool    `json:"from_template"`
}

type DatasourcePropertyCreateRequest struct {
	DatasourceID int     `json:"datasource_id" binding:"required"`
	Property     string  `json:"property" binding:"required,max=200"`
	Value        *string `json:"value"`
	Encrypted    *bool   `json:"encrypted"`
}

// DatasourcePropertyUpdateRequest mantém o valor atual quando Value é nulo.
type DatasourcePropertyUpdateRequest struct {
	Property  string  `json:"property" binding:"required,max=200"`
	Value     *string `json:"value"`
	Encrypted *bool   `json:"encrypted"`
}
