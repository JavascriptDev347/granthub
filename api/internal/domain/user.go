package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusPending  UserStatus = "pending"  // emailini hali tasdiqlamagan
	UserStatusActive   UserStatus = "active"   // tizimga kira oladi
	UserStatusDisabled UserStatus = "disabled" // admin bloklagan
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	FullName     string
	Language     string
	Status       UserStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) IsActive() bool { return u.Status == UserStatusActive }
