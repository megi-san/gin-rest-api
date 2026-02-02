package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (app *application) routes() http.Handler {
	g := gin.Default()

	v1 := g.Group("/api/v1")

	{
		events := v1.Group("/events")
		events.POST("", app.createEvent)
		events.GET("", app.getAllEvents)
		events.GET("/:id", app.getEvent)
		events.PUT("/:id", app.deleteEvent)
	}

	return g
}
