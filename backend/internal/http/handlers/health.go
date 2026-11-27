package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/config"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/dto"
	"github.com/keyadaniel56/refuconnect/backend/pkg/response"
)

type HealthHandler struct {
	cfg *config.Config
}

func NewHealthHandler(cfg *config.Config) *HealthHandler { return &HealthHandler{cfg: cfg} }

func (h *HealthHandler) Healthz(c *gin.Context) {
	response.OK(c, http.StatusOK, dto.HealthResponse{Status: "ok", Service: h.cfg.AppName, Env: h.cfg.AppEnv}, nil)
}

func (h *HealthHandler) Readyz(c *gin.Context) {
	response.OK(c, http.StatusOK, gin.H{"status": "ready"}, nil)
}

func (h *HealthHandler) Bootstrap(c *gin.Context) {
	response.OK(c, http.StatusOK, dto.BootstrapResponse{
		Languages: []string{"en", "sw", "so", "om", "ar"},
		Locations: []string{"Kakuma 1", "Kakuma 2", "Kakuma 3", "Kakuma 4", "Kalobeyei Village 1", "Kalobeyei Village 2 & 3", "Kakuma Town"},
		Categories: map[string][]string{
			"services":      {"legal_protection", "healthcare", "education", "food_aid", "mental_wellness"},
			"opportunities": {"local_job", "remote_job", "grant", "micro_enterprise", "training"},
			"education":     {"scholarship", "language_course", "vocational_training", "higher_education"},
		},
		Features: map[string]bool{
			"anonymous_browsing": true,
			"offline_cache_ui":   true,
			"sms_alerts":         false,
			"ussd":               false,
			"mobile_money":       false,
		},
	}, nil)
}
