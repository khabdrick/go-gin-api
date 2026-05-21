package main

import (
  swaggerFiles "github.com/swaggo/files"
  ginSwagger "github.com/swaggo/gin-swagger"
  "go-gin-api/handlers"

  _ "go-gin-api/docs"

  "github.com/gin-gonic/gin"
)

// @title Grocery Management API
// @version 1.0
// @description A simple CRUD API for managing grocery inventory.
// @host localhost:8080
// @BasePath /
func main() {
  r := gin.Default()

  r.POST("/groceries", handlers.AddGroceryItem)
  r.GET("/groceries", handlers.ListGroceryItems)
  r.GET("/groceries/:id", handlers.GetGroceryItem)
  r.PUT("/groceries/:id", handlers.UpdateGroceryItem)
  r.DELETE("/groceries/:id", handlers.DeleteGroceryItem)

  r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
  r.Run()
}
