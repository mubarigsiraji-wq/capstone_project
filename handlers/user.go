package handlers

import (
	"log/slog"
	"net/http"

	"github.com/Mubarik-Siraji/capstone-project/dtos"
	"github.com/Mubarik-Siraji/capstone-project/services"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService services.UserService
}

func RegisterUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var requestBody dtos.CreateUserDto

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Invalid request body",
			"is_success": false,
		})
		return
	}

	statusCode, err := h.userService.CreateUser(&requestBody)
	if err != nil {
		slog.Error("failed to create user", "error", err.Error())
		c.JSON(statusCode, gin.H{
			"message":    err.Error(),
			"is_success": false,
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"message":    "User created successfully",
		"is_success": true,
	})
}

func (h *UserHandler) LoginUser(c *gin.Context) {
	var requestBody dtos.LoginUserRequest
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Invalid request body",
			"is_success": false,
		})
		return
	}
	response, statusCode, err := h.userService.LoginUser(requestBody)
	if err != nil {
		slog.Error("failed to login user", "error", err.Error())
		c.JSON(statusCode, gin.H{
			"message":    err.Error(),
			"is_success": false,
		})
		return
	}
	c.JSON(statusCode, gin.H{
		"message":    "Login successful",
		"is_success": true,
		"data":       response,
	})
}


 func (h *UserHandler) WhoAmI(c *gin.Context) {
	 email := c.GetString("email")
	user, err := h.userService.WhoAmI(email)
	if err != nil {
		slog.Error("failed to retrieve user details(whoami)", "error", err.Error()) 
		c.JSON(http.StatusOK, gin.H{
		"message":    "Login successful",
		"is_success": true,
		"data":       nil,
	})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":    "Login successful",
		"is_success": true,
		"data":       user,
	})
	
}

func (h *UserHandler) RefreshToken(c *gin.Context) {
	email := c.GetString("email")

	response, statusCode, err := h.userService.RefreshAccessToken(email)

	if err != nil {

		slog.Info("failed to refresh token " , "error", err.Error())

		c.JSON(statusCode, gin.H{
			"message":    err.Error(),
			"is_success": false,
			"data":       nil,
		})
		return
	}
	

	c.JSON(statusCode, gin.H{
		"message":    "Token refreshed successfully",
		"is_success": true,
		"data":       response,
	})

}
// type AuthHandler struct {
// 	userService *services.UserService
// }

// func RegisterAuthHandler(userService *services.UserService) *AuthHandler {
// 	return &AuthHandler{userService: userService}
// }

// func (h *AuthHandler) Login(c *gin.Context) {
// 	var req dtos.LoginUserRequest

// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	resp, status, err := h.userService.LoginUser(req)
// 	if err != nil {
// 		c.JSON(status, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(status, resp)
// }
// func (h *AuthHandler) ForgotPassword(c *gin.Context) {
// 	// Implementation for forgot password
// }
