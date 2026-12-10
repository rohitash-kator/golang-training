package routes

import (
	"example.com/event-booking/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *gin.RouterGroup) {
	// Events
	eventGroup := app.Group("/events")
	eventGroup.Use(middlewares.Authenticate)
	eventGroup.GET("/", getEvents)
	eventGroup.GET("/:id", getEvent)
	eventGroup.POST("/", createEvent)
	eventGroup.PUT("/:id", updateEvent)
	eventGroup.DELETE("/:id", deleteEvent)

	// Auth
	app.POST("/signup", signup)
	app.POST("/login", login)

}
