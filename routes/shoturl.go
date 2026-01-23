package routes

import (
	"shoturl/handlers"

	"github.com/gin-gonic/gin"
)

func ShortURL(e *gin.Engine) {
	ShortURLMap := e.Group("/shorturl")
	{
		ShortURLMap.POST("", handlers.CreateShortURL)
	}

	e.GET("/m/:encoded", handlers.RedirectShortURL)
}
