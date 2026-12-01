package dto

type SusrUser struct {
	ID string `json:"id" db:"ID"`

	Name string `json:"name" db:"NAME"`
}

type AppScreen struct {
	ID int `json:"id" db:"id"`

	Code string `json:"code" db:"code"`

	Modulo int `json:"modulo" db:"modulo"`

	Nome string `json:"nome" db:"nome"`
}

type AppModuleScreen struct {
	ID int `json:"id"`

	Code string `json:"code"`

	Nome string `json:"nome"`
}

type AppModule struct {
	ID int `json:"id"`

	Code string `json:"code"`

	Nome string `json:"nome"`

	Screens []AppModuleScreen `json:"screens"`
}

type UserScreenAccessUpdateRequest struct {
	ScreenIDs []int `json:"screen_ids"`
}

type UserScreenAccessResponse struct {
	UserID string `json:"user_id"`

	ScreenIDs []int `json:"screen_ids"`

	ScreenCodes []string `json:"screen_codes"`

	Restricted bool `json:"restricted"`
}

type MyScreenAccessResponse struct {
	ScreenIDs []int `json:"screen_ids"`

	ScreenCodes []string `json:"screen_codes"`

	Restricted bool `json:"restricted"`
}
