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

type projectRepo struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) repository.ProjectRepository {
	return &projectRepo{pool: pool}
}

func (r *projectRepo) Create(ctx context.Context, proj entity.Project) (entity.Project, error) {
	query := `
		INSERT INTO projects (id, name, description)
		VALUES ($1, $2, $3)
		RETURNING id, name, description
	`

	var created entity.Project
	err := r.pool.QueryRow(ctx, query, proj.ID, proj.Name, proj.Description).
		Scan(&created.ID, &created.Name, &created.Description)

	if err != nil {
		return entity.Project{}, fmt.Errorf("postgres: create project: %w", err)
	}
	return created, nil
}

func (r *projectRepo) GetByID(ctx context.Context, id string) (entity.Project, error) {
	query := `
		SELECT id, name, description 
		FROM projects 
		WHERE id = $1
	`

	var proj entity.Project
	err := r.pool.QueryRow(ctx, query, id).
		Scan(&proj.ID, &proj.Name, &proj.Description)

	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Project{}, entity.ErrNotFound
	}
	if err != nil {
		return entity.Project{}, fmt.Errorf("postgres: get project: %w", err)
	}
	return proj, nil
}

func (r *projectRepo) List(ctx context.Context) ([]entity.Project, error) {
	query := `
		SELECT id, name, description 
		FROM projects 
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("postgres: list projects: %w", err)
	}
	defer rows.Close()

	var projects []entity.Project
	for rows.Next() {
		var p entity.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description); err != nil {
			return nil, fmt.Errorf("postgres: scan project: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate projects: %w", err)
	}
	return projects, nil
}
