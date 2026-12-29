package dto

type ErrorResponse struct {
	Message string `json:"message"`
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Driver   string `json:"driver"`
}

type DashboardResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}
