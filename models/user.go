package models

import "time"

type Role string

const (
	RoleAdmin          Role = "admin"
	RoleStudentAffairs Role = "student_affairs"
	RoleStudent        Role = "student"
	RoleCashier        Role = "cashier"
)

type User struct {
	ID           uint      `json:"id"`
	FullName     string    `json:"fullname"`
	EmailAddress string    `json:"emailaddress"`
	Password     string    `json:"-"`
	LastLoginAt  string    `gorm:"column:last_login_at" json:"lastLoginAt"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	DeletedAt    time.Time `json:"deletedAt"`

	// ResetToken       *string
	// ResetTokenExpiry *time.Time
}
