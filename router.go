package main

import (
	"net/http"
	"prime-generator/view"

	"github.com/gin-gonic/gin"
)

func defineRoutes(server *gin.Engine, v *view.View) {
	// Health / Ping
	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok", "message": "pong"})
	})

	// Root routes
	server.POST("/prime/generate", v.GeneratePrime)
	server.GET("/prime/generate", v.GeneratePrime)
	server.GET("/prime/history", v.GetHistory)

	// v1 Versioned API Group
	v1 := server.Group("/v1")
	{
		v1.GET("/ping", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{"status": "ok", "message": "pong"})
		})
		v1.POST("/prime/generate", v.GeneratePrime)
		v1.GET("/prime/generate", v.GeneratePrime)
		v1.GET("/prime/history", v.GetHistory)
	}
}

// definrRoute is kept for backwards compatibility
func definrRoute(server *gin.Engine, v *view.View) {
	defineRoutes(server, v)
}
