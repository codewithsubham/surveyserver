package auth

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     Role   `json:"role" binding:"required,oneof=admin superadmin panalist client"`
}

type Role string

const (
	ADMIN      Role = "admin"
	SUPERADMIN Role = "superadmin"
	PANALIST   Role = "panalist"
	CLIENT     Role = "client"
)

// db model
type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"unique"`
	Password  string `gorm:"not null"`
	Role      Role   `gorm:"type:varchar(255);default:client"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
