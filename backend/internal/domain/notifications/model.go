package notifications

import "time"

type Notification struct {
	ID        string     `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    *string    `gorm:"type:uuid;index" json:"user_id,omitempty"`
	Channel   string     `gorm:"type:varchar(32);not null;index" json:"channel"`
	Template  string     `gorm:"type:varchar(128);not null" json:"template"`
	Payload   string     `gorm:"type:text" json:"payload,omitempty"`
	Status    string     `gorm:"type:varchar(32);not null;default:'pending';index" json:"status"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
