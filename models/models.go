package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"

	StatusReserved  = "予約中"
	StatusLent      = "貸出中"
	StatusReturned  = "返却済"
	StatusCancelled = "キャンセル"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Name         string `gorm:"size:50;not null"`
	Email        string `gorm:"size:255;not null;uniqueIndex"`
	PasswordHash string `gorm:"size:255;not null"`
	Role         string `gorm:"size:10;not null;default:member"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Reservations []Reservation
}

type Item struct {
	ID           uint   `gorm:"primaryKey"`
	Name         string `gorm:"size:100;not null"`
	Description  string `gorm:"type:text"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"` // 論理削除
	Reservations []Reservation
}

type Reservation struct {
	ID         uint       `gorm:"primaryKey"`
	UserID     uint       `gorm:"not null;index"`
	ItemID     uint       `gorm:"not null;index"`
	StartDate  time.Time  `gorm:"type:date;not null"`
	DueDate    time.Time  `gorm:"type:date;not null"`
	Status     string     `gorm:"size:10;not null"`
	LentAt     *time.Time `gorm:"type:date"`
	ReturnedAt *time.Time `gorm:"type:date"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	User       User
	Item       Item
}
