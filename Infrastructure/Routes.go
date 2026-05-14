package Infrastructure

import (
	"Album-Go/Controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(albumCtrl *Controllers.AlbumController) *gin.Engine {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.Static("/uploads", "./uploads")
	r.Static("/images/covers", "./uploads/images/covers")

	api := r.Group("/api/Album")
	{
		api.GET("", albumCtrl.GetAlbums)
		api.GET("/:id", albumCtrl.GetAlbumByID)
		api.POST("", albumCtrl.CreateAlbum)
		api.PUT("/:id", albumCtrl.UpdateAlbum)
		api.DELETE("/:id", albumCtrl.DeleteAlbum)
	}

	return r
}
