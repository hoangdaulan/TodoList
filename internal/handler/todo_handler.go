package handler

import (
	"selfStudy/internal/model"
	"selfStudy/internal/repository"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	repo repository.GormTodoRepository
}

func NewTodoHandler(repo *repository.GormTodoRepository) *TodoHandler {
	return &TodoHandler{repo: *repo}
}

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var req model.Todo
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	todo, err := h.repo.CreateTodo(req.Title)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, gin.H{"data": todo})
}

func (h *TodoHandler) GetTodos(c *gin.Context) {
	var todos, err = h.repo.GetTodos()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"data": todos})
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)
	if err := h.repo.DeleteTodo(id); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(204, gin.H{"data": "Todo deleted"})
}
