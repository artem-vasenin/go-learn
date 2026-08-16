package main

import (
	"database/sql"
	"fmt"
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

	var todos []Todo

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

func (s *TodoStore) CreateTodo(title string) error {
	_, err := s.db.Exec(`
		INSERT INTO todos (title)
		VALUES (?)
	`, title)

	return err
}

func (s *TodoStore) ToggleTodo(id int) error {
	result, err := s.db.Exec(`
		UPDATE todos
		SET completed = NOT completed
		WHERE id = ?
	`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("todo with id %d not found", id)
	}

	return nil
}

func (s *TodoStore) DeleteTodo(id int) error {
	result, err := s.db.Exec(`
		DELETE FROM todos
		WHERE id = ?
	`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("todo with id %d not found", id)
	}

	return nil
}
