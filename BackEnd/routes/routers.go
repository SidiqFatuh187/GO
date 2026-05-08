package routes

import (
	"BackEnd/handlers"
	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	// auth routes
	api := r.Group("/api")
	{
		api.GET("/hello", func(c *gin.Context){
		{
			c.JSON(200, gin.H{"message": "Hello, World!"})
		}
		
		})
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
			auth.POST("/logout", handlers.Logout)
		}
	}
}