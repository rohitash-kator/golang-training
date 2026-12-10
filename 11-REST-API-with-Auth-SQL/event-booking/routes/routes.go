package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(app *gin.Engine) {
	// Events
	app.GET("/events", getEvents)
	app.GET("/events/:id", getEvent)
	app.POST("/events", createEvent)
	app.PUT("events/:id", updateEvent)
	app.DELETE("events/:id", deleteEvent)

	// Auth
	app.POST("/signup", signup)
	app.POST("/login", login)

}
