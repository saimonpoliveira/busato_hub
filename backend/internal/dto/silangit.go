package dto

type SilangitItem struct {
	ObjKey     string `json:"obj_key" db:"OBJ_KEY"`
	Ordination int    `json:"ordination" db:"ORDINATION"`
	ItemSave   string `json:"item_save" db:"ITEM_SAVE"`
	Label      string `json:"label" db:"LABEL"`
	IDAndLabel string `json:"id_and_label" db:"ID_AND_LABEL"`
}

type SilangitListResponse struct {
	Items []SilangitItem `json:"items"`
}
