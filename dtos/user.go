package dtos

import "github.com/Mubarik-Siraji/capstone-project/models"

type CreateUserDto struct {
	EmailAddress string `json:"emailAddress" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=8,max=128"`
	FullName     string `json:"fullName" binding:"required"`
	Role		 models.Role `json:"role" binding:"required,oneof=admin student_affairs student cashier"`
}

type LoginUserRequest struct {
	EmailAddress string `json:"emailAddress" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=8,max=128"`
}

type LoginUserResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	User         models.User `json:"user"`
}

type ForgotPasswordRequest struct {
	EmailAddress string `json:"emailAddress" binding:"required,email"`
}
type ResetPasswordRequest struct {
	ResetToken  string `json:"resetToken" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=8,max=128"`
}
