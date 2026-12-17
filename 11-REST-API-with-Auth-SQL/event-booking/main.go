package main

import (
	"net/http"

	"example.com/event-booking/db"
	"example.com/event-booking/routes"
	"github.com/gin-gonic/gin" // Gin framework
)

func main() {
	db.InitDB()
	app := gin.Default()

	// GET, POST, PUT, PATCH, DELETE
	app.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "Server is working"})
	})

	apiGroup := app.Group("/api")
	routes.RegisterRoutes(apiGroup)

	app.Run(":8080") // localhost:8080

}
