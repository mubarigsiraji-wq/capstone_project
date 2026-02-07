package models

import "time"

type Class struct {
	ID           uint      ` json:"id"`
	Title        string    ` json:"title"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	AcademicYear string    `json:"academic_year"`
}

