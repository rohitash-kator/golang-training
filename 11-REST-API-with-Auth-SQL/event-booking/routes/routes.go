package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(app *gin.Engine) {
	// Events
	app.GET("/events", getEvents)
	app.GET("/events/:id", getEvent)
	app.POST("/events", createEvent)
	app.PUT("events/:id", updateEvent)
	app.DELETE("events/:id", deleteEvent)

	// Users
	app.POST("/signup", signup)
}
