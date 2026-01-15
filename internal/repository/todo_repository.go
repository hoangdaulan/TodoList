package repository

import "selfStudy/internal/model"

type TodoRepository interface {
	CreateTodo(title string) (*model.Todo, error)
	GetTodos() ([]model.Todo, error)
	DeleteTodo(id int) error
}
