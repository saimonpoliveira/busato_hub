package dto

type Script struct {
	ID          int    `json:"id" db:"id"`
	Code        string `json:"code" db:"code"`
	Description string `json:"description" db:"description"`
	Type        string `json:"type" db:"type"`
	ScriptText  string `json:"script_text" db:"script_text"`
}

// Type é opcional nos pedidos: sem informar, o script é gravado como SQL.
type ScriptCreateRequest struct {
	Code        string `json:"code" binding:"required,max=100"`
	Description string `json:"description" binding:"required,max=100"`
	Type        string `json:"type"`
	ScriptText  string `json:"script_text" binding:"required"`
}

type ScriptUpdateRequest struct {
	Code        string `json:"code" binding:"required,max=100"`
	Description string `json:"description" binding:"required,max=100"`
	Type        string `json:"type"`
	ScriptText  string `json:"script_text" binding:"required"`
}
