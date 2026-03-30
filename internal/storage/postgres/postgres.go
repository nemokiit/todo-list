package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"todolist/internal/storage"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	DB *pgxpool.Pool
}

func New(stringPath string) (*Storage, error) {
	const op = "storage.postgres.New"

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, stringPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err = pool.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{DB: pool}, nil
}

func (s *Storage) AddTask(ctx context.Context, title string) (int64, error) {
	const op = "postgres.AddTask"

	var id int64

	queryAddTask := "INSERT INTO tasks (title) VALUES ($1) RETURNING id"

	err := s.DB.QueryRow(ctx, queryAddTask, title).Scan(&id)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" {
				return 0, storage.ErrTaskExists
			}
		}

		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) GetTasks(ctx context.Context) ([]storage.Task, error) {
	const op = "postgres.GetTasks"

	query := "SELECT * FROM tasks"

	rows, err := s.DB.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tasks := make([]storage.Task, 0)

	for rows.Next() {
		var t storage.Task

		err = rows.Scan(&t.ID, &t.Title, &t.IsCompleted, &t.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		tasks = append(tasks, t)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return tasks, nil
}

func (s *Storage) UpdateTask(ctx context.Context, id int64) error {
	const op = "postgres.UpdateTask"

	query := "UPDATE tasks SET is_done = NOT is_done WHERE id = $1"

	res, err := s.DB.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", op, storage.ErrTaskNotFound)
	}

	return nil
}

func (s *Storage) DeleteTask(ctx context.Context, id int64) error {
	const op = "postgres.DeleteTask"

	query := "DELETE FROM tasks WHERE id = $1"

	res, err := s.DB.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", op, storage.ErrTaskNotFound)
	}

	return nil
}
