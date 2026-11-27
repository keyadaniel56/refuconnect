package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/keyadaniel56/refuconnect/backend/internal/config"
	"github.com/keyadaniel56/refuconnect/backend/internal/db"
	"github.com/keyadaniel56/refuconnect/backend/internal/http/routes"
	applogger "github.com/keyadaniel56/refuconnect/backend/pkg/logger"
	"gorm.io/gorm"
)

func main() {
	logger := applogger.New()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	var database *gorm.DB
	database, err = db.Connect(cfg)
	if err != nil {
		logger.Errorf("database connection failed: %v", err)
		logger.Infof("starting API without DB connection; set DB_* env vars and ensure Postgres is running")
	} else {
		if err := db.AutoMigrate(database); err != nil {
			logger.Errorf("auto-migrate failed: %v", err)
		} else {
			logger.Infof("database connected and migrated")
		}
	}

	r := gin.New()
	routes.Register(r, cfg, database)

	logger.Infof("starting %s on %s (%s)", cfg.AppName, cfg.HTTPAddr(), cfg.AppEnv)
	if err := r.Run(cfg.HTTPAddr()); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
