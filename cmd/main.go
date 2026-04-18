package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/nainghtetlinn/go-movie/routes"
)

func main() {
	router := gin.Default()

	router.GET("/ping", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "Pong")
	})

	routes.SetupUnprotectedRoutes(router)
	routes.SetupProtectedRoutes(router)

	if err := router.Run(":8080"); err != nil {
		os.Exit(1)
	}
}
