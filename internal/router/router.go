package router

import (
	"selfStudy/internal/handler"

	"github.com/gin-gonic/gin"
)

func TodoRoutes(r *gin.Engine, handler *handler.TodoHandler) {
	r.POST("/todos", handler.CreateTodo)
	r.GET("/todos", handler.GetTodos)
	r.DELETE("/todos/:id", handler.DeleteTodo)
}
