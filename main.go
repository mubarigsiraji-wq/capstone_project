package main

import (
	"fmt"
	
	"log/slog"
	


	"github.com/Mubarik-Siraji/capstone-project/infra"
	"github.com/Mubarik-Siraji/capstone-project/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	slog.Info("Starting application...")
	infra.InitEnv()
	
	config := infra.Configurations

	
	// create gin app
	r := gin.Default()

	// connect database
	slog.Info("Connecting to database...")
	db := infra.ConnectDB()

	// register routes (dependency injection starts here)
	routes.RegisterRoutes(r, db)

	
	r.Run(fmt.Sprintf(":%s" , config.Port))
}
