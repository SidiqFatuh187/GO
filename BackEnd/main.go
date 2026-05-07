package main

import (
    "BackEnd/database"
    "BackEnd/handlers"
    "BackEnd/middleware"
    "BackEnd/models"
    "BackEnd/routes"
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
)

func main() {
    // 1. Koneksi database
    database.Connect()

    // 2. Auto migrate tabel
    database.DB.AutoMigrate(
        &models.User{},
    )

    r := gin.Default()

    // 3. CORS (cukup satu, pakai middleware)
    r.Use(cors.New(middleware.CorsConfig()))

    // 4. Setup routes
    routes.Setup(r)

    api := r.Group("/api")
    {
        api.POST("/login", handlers.Login)
    }

    r.Run(":8080")
}