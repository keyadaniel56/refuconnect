package routes

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/config"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/handlers"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/middleware"
	"gorm.io/gorm"
)

func Register(r *gin.Engine, cfg *config.Config, db *gorm.DB) {
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.CORSAllowedOrigins))

	health := handlers.NewHealthHandler(cfg)
	authHandler := handlers.NewAuthHandler(db, cfg)
	listings := handlers.NewListingsHandler()

	r.GET("/healthz", health.Healthz)
	r.GET("/readyz", health.Readyz)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/meta/bootstrap", health.Bootstrap)
		v1.GET("/meta/translations", health.Translations)

		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		v1.GET("/me", middleware.AuthRequired(cfg.JWTSecret), authHandler.Me)

		v1.GET("/services", listings.ListServices)
		v1.GET("/services/:id", listings.GetService)
		v1.GET("/opportunities", listings.ListOpportunities)
		v1.GET("/opportunities/:id", listings.GetOpportunity)
		v1.GET("/education", listings.ListEducation)
		v1.GET("/education/:id", listings.GetEducation)
	}

	registerFrontend(r, resolveFrontendDir(cfg.FrontendDir))
}

func resolveFrontendDir(configured string) string {
	candidates := []string{configured, "frontend", "../frontend", "../../frontend", "../../../frontend"}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		index := filepath.Join(c, "index.html")
		if info, err := os.Stat(index); err == nil && !info.IsDir() {
			return c
		}
	}
	return configured
}

func registerFrontend(r *gin.Engine, frontendDir string) {
	if frontendDir == "" {
		return
	}
	if info, err := os.Stat(frontendDir); err != nil || !info.IsDir() {
		return
	}

	assetsDir := filepath.Join(frontendDir, "assets")
	if info, err := os.Stat(assetsDir); err == nil && info.IsDir() {
		r.Static("/assets", assetsDir)
	}
	manifest := filepath.Join(frontendDir, "manifest.webmanifest")
	if _, err := os.Stat(manifest); err == nil {
		r.StaticFile("/manifest.webmanifest", manifest)
	}

	htmlFiles, err := filepath.Glob(filepath.Join(frontendDir, "*.html"))
	if err == nil {
		for _, f := range htmlFiles {
			base := filepath.Base(f)
			filePath := f
			cleanPath := "/" + strings.TrimSuffix(base, ".html")
			if base == "index.html" {
				cleanPath = "/"
				r.StaticFile("/index.html", filePath)
				r.StaticFile("/", filePath)
				continue
			}
			r.StaticFile(cleanPath, filePath)
			r.GET("/"+base, func(target string) gin.HandlerFunc {
				return func(c *gin.Context) { c.Redirect(301, target) }
			}(cleanPath))
		}
	}

	indexPath := filepath.Join(frontendDir, "index.html")
	if _, err := os.Stat(indexPath); err == nil {
		r.NoRoute(func(c *gin.Context) {
			c.File(indexPath)
		})
	}
}
