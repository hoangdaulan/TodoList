package main

import (
	"fmt"
	"os"

	db2 "selfStudy/internal/db"
	"selfStudy/internal/handler"
	"selfStudy/internal/model"
	"selfStudy/internal/repository"
	"selfStudy/internal/router"
	"selfStudy/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db := db2.ConnectPostgres(dsn)

	err := db.AutoMigrate(&model.Todo{})
	if err != nil {
		panic(err)
	}

	r := gin.Default()
	r.Use(middleware.Logger())

	repo := repository.NewGormTodoRepository(db)
	handler := handler.NewTodoHandler(repo)

	router.TodoRoutes(r, handler)

	r.Run(":8080")
}
