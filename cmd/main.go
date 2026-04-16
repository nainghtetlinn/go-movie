package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/nainghtetlinn/go-movie/controllers"
)

func main() {
	router := gin.Default()

	router.GET("/ping", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "Pong")
	})

	router.GET("/movies", controllers.GetMovies())
	router.GET("/movies/:imdb_id", controllers.GetMovie())
	router.POST("/movies", controllers.AddMovie())

	if err := router.Run(":8080"); err != nil {
		os.Exit(1)
	}
}
