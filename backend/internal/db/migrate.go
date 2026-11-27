package db

import (
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/applications"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/community"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/education"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/notifications"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/opportunities"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/partners"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/services"
	"github.com/keyadaniel56/refuconnect/backend/internal/domain/users"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&users.User{},
		&users.UserProfile{},
		&partners.Partner{},
		&services.Location{},
		&services.Service{},
		&opportunities.Opportunity{},
		&education.EducationProgram{},
		&applications.Application{},
		&applications.SavedItem{},
		&community.Report{},
		&notifications.Notification{},
	)
}
