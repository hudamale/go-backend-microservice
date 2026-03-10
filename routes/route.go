package routes

import (
	"database/sql"

	"go-backend-microservice/internal/handler"
	"go-backend-microservice/internal/repository"
	"go-backend-microservice/internal/service"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, db *sql.DB) {

	repo := &repository.UserRepository{DB: db}
	service := &service.UserService{Repo: repo}
	handler := &handler.UserHandler{Service: service}

	r.GET("/users", handler.GetUsers)
	r.GET("/users/:id", handler.GetUser)
	r.POST("/users", handler.CreateUser)
	r.PUT("/users/:id", handler.UpdateUser)
	r.DELETE("/users/:id", handler.DeleteUser)
}
