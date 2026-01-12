package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	ID        uuid.UUID
	Email     string
	FullName  string
	Status    UserStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUser(email, fullName string) *User {
	return &User{
		ID:        uuid.New(),
		Email:     email,
		FullName:  fullName,
		Status:    UserStatusActive,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

func (u *User) CanTransact() bool {
	return u.Status == UserStatusActive
}

func (u *User) Suspend() *User {
	updated := *u
	updated.Status = UserStatusSuspended
	updated.UpdatedAt = time.Now().UTC()
	return &updated
}

func (u *User) Activate() *User {
	updated := *u
	updated.Status = UserStatusActive
	updated.UpdatedAt = time.Now().UTC()
	return &updated
}
