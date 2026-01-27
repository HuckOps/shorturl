package routes

import (
	"shoturl/handlers"
	"shoturl/utils"

	"github.com/gin-gonic/gin"
)

func ShortURL(e *gin.Engine) {
	ShortURLMap := e.Group("/api/shorturl")
	{
		ShortURLMap.POST("", utils.AuthMiddleware(), handlers.CreateShortURL)
		ShortURLMap.GET("", utils.AuthMiddleware(), handlers.GetShortURLsByUserIDPagination)
		ShortURLMap.DELETE("/:id", utils.AuthMiddleware(), handlers.DeleteShortURL)
	}

	e.GET("/m/:encoded", handlers.RedirectShortURL)
}
