package dto

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total,omitempty"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Env     string `json:"env"`
}

type BootstrapResponse struct {
	Languages  []string            `json:"languages"`
	Locations  []string            `json:"locations"`
	Categories map[string][]string `json:"categories"`
	Features   map[string]bool     `json:"features"`
}
