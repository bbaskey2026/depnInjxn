package models

import (
	"time"

	"gorm.io/gorm"
)

// UserRole defines the type for user roles
type UserRole string

const (
	RoleAdmin    UserRole = "admin"
	RoleCustomer UserRole = "customer"
)

// User represents the user entity in the database
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"          json:"id"`
	FirstName string         `gorm:"type:varchar(100);not null"        json:"first_name"`
	LastName  string         `gorm:"type:varchar(100);not null"        json:"last_name"`
	Email     string         `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Phone     string         `gorm:"type:varchar(20);uniqueIndex"      json:"phone"`
	Password  string         `gorm:"type:varchar(255);not null"        json:"-"`
	Role      UserRole       `gorm:"type:varchar(20);default:'customer'" json:"role"`
	IsActive  bool           `gorm:"default:true"                      json:"is_active"`
	Accounts  []Account      `gorm:"foreignKey:UserID"                 json:"accounts,omitempty"`
	CreatedAt time.Time      `                                         json:"created_at"`
	UpdatedAt time.Time      `                                         json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                             json:"-"`
}

// TableName overrides the table name
func (User) TableName() string {
	return "users"
}

// FullName returns the user's full name
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}
