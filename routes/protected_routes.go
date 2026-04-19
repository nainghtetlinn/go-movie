package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/nainghtetlinn/go-movie/controllers"
	"github.com/nainghtetlinn/go-movie/middleware"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movie/:imdb_id", controllers.GetMovie())
	router.POST("/addmovie", controllers.AddMovie())
	router.GET("/recommendedmovies", controllers.GetRecommendedMovies())
	router.PATCH("/updatereview/:imdb_id", controllers.AdminReviewUpdate())
}
