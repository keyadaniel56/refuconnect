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

func (h *HealthHandler) Translations(c *gin.Context) {
	lang := c.DefaultQuery("lang", "en")
	supported := map[string]bool{"en": true, "sw": true, "so": true, "om": true, "ar": true}
	if !supported[lang] {
		lang = "en"
	}
	translations := map[string]map[string]string{
		"en": {"nav_pillars": "Pillars", "nav_how": "How it works", "nav_impact": "Impact", "nav_get_started": "Get Started", "nav_dashboard": "Dashboard", "services": "Services", "opportunities": "Opportunities", "education": "Education", "community": "Community", "welcome": "Welcome to RefuConnect", "signin": "Sign in", "register": "Complete Setup & Explore Opportunities"},
		"sw": {"nav_pillars": "Nguzo", "nav_how": "Jinsi inavyofanya kazi", "nav_impact": "Athari", "nav_get_started": "Anza", "nav_dashboard": "Dashibodi", "services": "Huduma", "opportunities": "Fursa", "education": "Elimu", "community": "Jamii", "welcome": "Karibu RefuConnect", "signin": "Ingia", "register": "Kamilisha Usanidi na Chunguza Fursa"},
		"so": {"nav_pillars": "Tiirarka", "nav_how": "Sida ay u shaqeyso", "nav_impact": "Saamaynta", "nav_get_started": "Bilow", "nav_dashboard": "Dashboard", "services": "Adeegyo", "opportunities": "Fursado", "education": "Waxbarasho", "community": "Bulsho", "welcome": "Ku soo dhawoow RefuConnect", "signin": "Gal", "register": "Dhammaystir dejinta oo sahaminta fursadaha"},
		"om": {"nav_pillars": "Utubaawwan", "nav_how": "Akka hojjetu", "nav_impact": "Dhiibbaa", "nav_get_started": "Jalqabi", "nav_dashboard": "Daashboordii", "services": "Tajaajiloota", "opportunities": "Carraa", "education": "Barnoota", "community": "Hawaasa", "welcome": "Baga nagaan dhuftan RefuConnect", "signin": "Seeni", "register": "Qopheessaa xumuriitii carraa ilaali"},
		"ar": {"nav_pillars": "الركائز", "nav_how": "كيف يعمل", "nav_impact": "الأثر", "nav_get_started": "ابدأ", "nav_dashboard": "لوحة التحكم", "services": "الخدمات", "opportunities": "الفرص", "education": "التعليم", "community": "المجتمع", "welcome": "مرحبًا بك في RefuConnect", "signin": "تسجيل الدخول", "register": "أكمل الإعداد واستكشف الفرص"},
	}
	response.OK(c, http.StatusOK, gin.H{"lang": lang, "translations": translations[lang], "supported": []string{"en", "sw", "so", "om", "ar"}}, nil)
}
