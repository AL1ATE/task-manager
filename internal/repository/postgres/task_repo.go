package postgres

import (
	"context"
	"errors"
	"fmt"
	"taskmanager/internal/entity"
	"taskmanager/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type taskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) repository.TaskRepository {
	return &taskRepository{pool: pool}
}

func (r *taskRepository) Create(ctx context.Context, task entity.Task) (entity.Task, error) {
	query := `
		INSERT INTO tasks (id, number, title, description, status, author_id, assignee_id, project_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, number, title, description, status, author_id, assignee_id, project_id, created_at, updated_at
	`

	var created entity.Task
	err := r.pool.QueryRow(ctx, query,
		task.ID, task.Number, task.Title, task.Description, string(task.Status),
		task.AuthorID, task.AssigneeID, task.ProjectID,
		task.CreatedAt, task.UpdatedAt,
	).Scan(
		&created.ID, &created.Number, &created.Title, &created.Description,
		&created.Status, &created.AuthorID, &created.AssigneeID, &created.ProjectID,
		&created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return entity.Task{}, fmt.Errorf("db create task: %w", err)
	}

	return created, nil
}

func (r *taskRepository) GetByID(ctx context.Context, id string) (entity.Task, error) {
	query := `SELECT id, number, title, description, status, author_id, assignee_id, project_id, created_at, updated_at
			  FROM tasks WHERE id = $1`

	var task entity.Task
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&task.ID, &task.Number, &task.Title, &task.Description, &task.Status,
		&task.AuthorID, &task.AssigneeID, &task.ProjectID, &task.CreatedAt, &task.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Task{}, entity.ErrNotFound
	}
	if err != nil {
		return entity.Task{}, fmt.Errorf("db get task: %w", err)
	}
	return task, nil
}

func (r *taskRepository) Update(ctx context.Context, id string, updates entity.Task) (entity.Task, error) {
	query := `
		UPDATE tasks 
		SET title = $2, description = $3, status = $4, assignee_id = $5, updated_at = $6
		WHERE id = $1
		RETURNING id, number, title, description, status, author_id, assignee_id, project_id, created_at, updated_at
	`

	var updated entity.Task
	err := r.pool.QueryRow(ctx, query,
		id, updates.Title, updates.Description, string(updates.Status), updates.AssigneeID, updates.UpdatedAt,
	).Scan(
		&updated.ID, &updated.Number, &updated.Title, &updated.Description, &updated.Status,
		&updated.AuthorID, &updated.AssigneeID, &updated.ProjectID, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Task{}, entity.ErrNotFound
	}
	if err != nil {
		return entity.Task{}, fmt.Errorf("db update task: %w", err)
	}
	return updated, nil
}

func (r *taskRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("db delete task: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *taskRepository) List(ctx context.Context, filter entity.TaskFilter) ([]entity.Task, int, error) {
	countQuery := `SELECT COUNT(*) FROM tasks WHERE 1=1`

	dataQuery := `
		SELECT id, number, title, description, status, author_id, assignee_id, project_id, created_at, updated_at
		FROM tasks 
		WHERE 1=1
	`

	args := []interface{}{}
	argIdx := 1

	if filter.ProjectID != nil {
		countQuery += fmt.Sprintf(" AND project_id = $%d", argIdx)
		dataQuery += fmt.Sprintf(" AND project_id = $%d", argIdx)
		args = append(args, *filter.ProjectID)
		argIdx++
	}
	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		dataQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, string(*filter.Status))
		argIdx++
	}

	var total int
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("db count tasks: %w", err)
	}

	dataQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	dataArgs := append(args, filter.Limit, (filter.Page-1)*filter.Limit)

	rows, err := r.pool.Query(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("db list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []entity.Task
	for rows.Next() {
		var t entity.Task
		if err := rows.Scan(
			&t.ID, &t.Number, &t.Title, &t.Description, &t.Status,
			&t.AuthorID, &t.AssigneeID, &t.ProjectID, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("db scan task: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("db rows iteration: %w", err)
	}

	return tasks, total, nil
}
