package main

import (
	"fmt"
	"github.com/Ahm3d5haikh/go-gin-solid-api/config"
	"github.com/Ahm3d5haikh/go-gin-solid-api/routes"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to DB
	config.ConnectDB()
	defer config.DB.Close()

	r := gin.Default()

	routes.RegisterBookRoutes(r)

	port := os.Getenv("PORT")
	if port == ""{
		port ="8080"
	}

	fmt.Println("🚀 Server running on port:", port)
	r.Run(":" + port)
}