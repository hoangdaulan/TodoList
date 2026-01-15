package repository

import (
	"selfStudy/internal/model"

	"gorm.io/gorm"
)

type GormTodoRepository struct {
	DB *gorm.DB
}

func NewGormTodoRepository(db *gorm.DB) *GormTodoRepository {
	return &GormTodoRepository{DB: db}
}

/*
	GormTodoRepository implements the TodoRepository interface using GORM for PostgreSQL do có đầy đủ các method
	của interface TodoRepository nên tự động implement.

	VD:
	type Animal interface {
		Speak() string
	}
	---
	type Dog struct {}
	func (d Dog) Speak() string {
		return "Woof!"
	}
	---
	Ở đây Dog implement interface Animal vì có đầy đủ method Speak().
*/

func (r *GormTodoRepository) CreateTodo(title string) (*model.Todo, error) {
	todo := &model.Todo{Title: title, Completed: false}
	if err := r.DB.Create(todo).Error; err != nil {
		return nil, err
	}
	return todo, nil
}

func (r *GormTodoRepository) GetTodos() ([]model.Todo, error) {
	var todos = []model.Todo{}
	if err := r.DB.Find(&todos).Error; err != nil {
		return nil, err
	}
	return todos, nil
}

func (r *GormTodoRepository) DeleteTodo(id int) error {
	if err := r.DB.Delete(&model.Todo{}, id).Error; err != nil {
		return err
	}
	return nil
}
