package dto

type RegisterRequest struct {
	Role              string `json:"role" binding:"required"`
	Phone             string `json:"phone"`
	Email             string `json:"email" binding:"omitempty,email"`
	Password          string `json:"password"`
	DisplayName       string `json:"display_name"`
	PreferredLanguage string `json:"preferred_language"`
	LocationZoneID    string `json:"location_zone_id"`
	Anonymous         bool   `json:"anonymous"`
}

type LoginRequest struct {
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID                string  `json:"id"`
	Role              string  `json:"role"`
	Phone             string  `json:"phone,omitempty"`
	Email             string  `json:"email,omitempty"`
	DisplayName       string  `json:"display_name,omitempty"`
	PreferredLanguage string  `json:"preferred_language"`
	LocationZoneID    *string `json:"location_zone_id,omitempty"`
	Anonymous         bool    `json:"anonymous"`
	Status            string  `json:"status"`
}

type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token,omitempty"`
	User         UserResponse `json:"user"`
}
