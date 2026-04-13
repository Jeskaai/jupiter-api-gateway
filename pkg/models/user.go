package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Email         string    `gorm:"size:150;unique;not null"`
	PasswordHash  string    `gorm:"size:255;not null"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
}