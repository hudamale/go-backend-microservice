package main

import (
	"log"

	"go-backend-microservice/pkg/database"
	"go-backend-microservice/routes"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db := database.Connect()

	r := gin.Default()

	routes.RegisterRoutes(r, db)

	r.Run(":8080")
}
