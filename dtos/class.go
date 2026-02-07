package dtos

type CreateClassRequestDTO struct {
	Title        string `json:"title" binding:"required"`
	AcademicYear string `json:"academic_year" binding:"required"`
}
