package main

import (
	"context"
	"database/sql"
	"fmt"
)

type App struct {
	ctx       context.Context
	db        *sql.DB
	todoStore *TodoStore
}

func NewApp() (*App, error) {
	db, err := openDatabase()
	if err != nil {
		return nil, err
	}

	return &App{
		db: db,
		todoStore: &TodoStore{
			db: db,
		},
	}, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	if err := a.db.Close(); err != nil {
		fmt.Println("database close error:", err)
	}
}

func (a *App) GetTodos() ([]Todo, error) {
	return a.todoStore.GetTodos()
}

func (a *App) CreateTodo(title string) (Todo, error) {
	return a.todoStore.CreateTodo(title)
}

func (a *App) ToggleTodo(id int) (Todo, error) {
	return a.todoStore.ToggleTodo(id)
}

func (a *App) DeleteTodo(id int) error {
	return a.todoStore.DeleteTodo(id)
}
