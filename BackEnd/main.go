package main

import (
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

    r.Use(cors.New(cors.Config{
        AllowOrigins: []string{
            "http://localhost:5173",
            "http://127.0.0.1:5173",
        },
        AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
        AllowHeaders: []string{"Origin", "Content-Type"},
    }))

    api := r.Group("/api")
    {
        api.GET("/hello", func(c *gin.Context) {  // ← h kecil
            c.JSON(200, gin.H{"message": "Hello dari Gin!"})
        })
    }

    r.Run(":8080")
}