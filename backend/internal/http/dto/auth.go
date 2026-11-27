package dto

type RegisterRequest struct {
	Role              string `json:"role" binding:"required"`
	Phone             string `json:"phone"`
	Email             string `json:"email"`
	DisplayName       string `json:"display_name"`
	PreferredLanguage string `json:"preferred_language"`
	LocationZoneID    string `json:"location_zone_id"`
	Anonymous         bool   `json:"anonymous"`
}

type LoginRequest struct {
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken  string      `json:"access_token,omitempty"`
	RefreshToken string      `json:"refresh_token,omitempty"`
	User         interface{} `json:"user,omitempty"`
}
