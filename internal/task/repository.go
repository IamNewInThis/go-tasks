/*
Archivo repository es para manejar acceso a la BD (SQL)
no tener que crear todo desde el handler. Separa la lógica de acceso a datos.
*/
package tasks

import (
	"context"

	"github.com/jackc/pgx/v4"
)

type Repository struct {
	db *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetAll(ctx context.Context) ([]Task, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, completed, created_at
		FROM tasks
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func (r *Repository) Create(ctx context.Context, title string) (Task, error) {
	var t Task

	err := r.db.QueryRow(ctx, `
		INSERT INTO tasks (title)
		VALUES ($1)
		RETURNING id, title, completed, created_at
	`, title).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)

	return t, err
}
