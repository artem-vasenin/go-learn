package main

import (
	"database/sql"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type TodoStore struct {
	db *sql.DB
}

func (s *TodoStore) GetTodos() ([]Todo, error) {
	rows, err := s.db.Query(`
		SELECT id, title, completed
		FROM todos
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := make([]Todo, 0)

	for rows.Next() {
		var todo Todo

		if err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
		); err != nil {
			return nil, err
		}

		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (s *TodoStore) CreateTodo(title string) (Todo, error) {
	result, err := s.db.Exec(`
		INSERT INTO todos (title, completed)
		VALUES (?, ?)
	`, title, false)
	if err != nil {
		return Todo{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Todo{}, err
	}

	return Todo{
		ID:        int(id),
		Title:     title,
		Completed: false,
	}, nil
}

func (s *TodoStore) ToggleTodo(id int) (Todo, error) {
	var todo Todo

	err := s.db.QueryRow(`
		SELECT id, title, completed
		FROM todos
		WHERE id = ?
	`, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
	)
	if err != nil {
		return Todo{}, err
	}

	todo.Completed = !todo.Completed

	_, err = s.db.Exec(`
		UPDATE todos
		SET completed = ?
		WHERE id = ?
	`, todo.Completed, todo.ID)
	if err != nil {
		return Todo{}, err
	}

	return todo, nil
}

func (s *TodoStore) DeleteTodo(id int) error {
	_, err := s.db.Exec(`
		DELETE FROM todos
		WHERE id = ?
	`, id)

	return err
}
