package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nainghtetlinn/go-movie/controllers"
)

func SetupUnprotectedRoutes(router *gin.Engine) {
	router.GET("/movies", controllers.GetMovies())
	router.POST("/register", controllers.RegisterUser())
	router.POST("/login", controllers.LoginUser())
	router.PATCH("/updatereview/:imdb_id", controllers.AdminReviewUpdate())
}
