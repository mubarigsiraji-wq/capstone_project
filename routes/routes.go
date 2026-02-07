package routes

import (
	"github.com/Mubarik-Siraji/capstone-project/handlers"
	"github.com/Mubarik-Siraji/capstone-project/middlewares"
	"github.com/Mubarik-Siraji/capstone-project/repository"
	"github.com/Mubarik-Siraji/capstone-project/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {

	// dependency chain
	userRepo := repository.RegisterUserRepo(db)
	userService := services.RegisterUserService(userRepo)
	userHandler := handlers.RegisterUserHandler(*userService)
	classHandler := handlers.RegisterClassHandler()

	api := r.Group("/api")
	user := api.Group("/user")
	// routes/auth_routes.go
	// auth := api.Group("/auth")
	// {
	// 	auth.POST("/login", userHandler.LoginUser)
	// }

	{
		user.POST("/create", middlewares.Authenticate(), middlewares.RequireRole("admin"), userHandler.CreateUser)
		user.POST("/login", userHandler.LoginUser)
		user.GET("/whoami", middlewares.Authenticate(),middlewares.Authenticate(),middlewares.RequireRole("admin", "student_affairs", "cashier"), userHandler.WhoAmI)
		user.POST("/refresh-token", middlewares.RefreshAuthenticate(), userHandler.RefreshToken)

	}
	classGroup := api.Group("/class")
	{
		classGroup.POST("/create", middlewares.Authenticate(), middlewares.RequireRole("admin", "student_affairs"), classHandler.CreateClass)
		classGroup.GET("/list", middlewares.Authenticate(), middlewares.RequireRole("admin", "student_affairs", "cashier"), classHandler.FindAll)
		classGroup.GET("/details/:classId", middlewares.Authenticate(), middlewares.RequireRole("admin", "student_affairs", "cashier"), classHandler.FindByID)
	}
}
