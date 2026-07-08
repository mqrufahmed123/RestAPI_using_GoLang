package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"learning_go/internal/models"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository interface {
	Create(ctx context.Context, userID int64, title, description string) (*models.Task, error)
	GetByID(ctx context.Context, id int64) (*models.Task, error)
	List(ctx context.Context, userID int64, status *models.TaskStatus, limit, offset int) ([]*models.Task, int, error)
	Update(ctx context.Context, task *models.Task) error
	Delete(ctx context.Context, id int64) error
}

type sqliteTaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &sqliteTaskRepository{db: db}
}

func (r *sqliteTaskRepository) Create(ctx context.Context, userID int64, title, description string) (*models.Task, error) {
	query := `
		INSERT INTO tasks (user_id, title, description, status)
		VALUES (?, ?, ?, 'pending')
		RETURNING id, user_id, title, description, status, created_at, updated_at
	`

	var task models.Task
	err := r.db.QueryRowContext(ctx, query, userID, title, description).Scan(
		&task.ID,
		&task.UserID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	return &task, nil
}

func (r *sqliteTaskRepository) GetByID(ctx context.Context, id int64) (*models.Task, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = ?
	`

	var task models.Task
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.UserID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("failed to get task by id: %w", err)
	}

	return &task, nil
}

func (r *sqliteTaskRepository) List(ctx context.Context, userID int64, status *models.TaskStatus, limit, offset int) ([]*models.Task, int, error) {
	// 1. Get total count
	countQuery := `SELECT COUNT(*) FROM tasks WHERE user_id = ?`
	countArgs := []interface{}{userID}

	if status != nil {
		countQuery += " AND status = ?"
		countArgs = append(countArgs, *status)
	}

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks: %w", err)
	}

	// 2. Get rows
	rowsQuery := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE user_id = ?
	`
	rowsArgs := []interface{}{userID}

	if status != nil {
		rowsQuery += " AND status = ?"
		rowsArgs = append(rowsArgs, *status)
	}

	rowsQuery += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	rowsArgs = append(rowsArgs, limit, offset)

	rows, err := r.db.QueryContext(ctx, rowsQuery, rowsArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		var task models.Task
		err := rows.Scan(
			&task.ID,
			&task.UserID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan task row: %w", err)
		}
		tasks = append(tasks, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error reading task rows: %w", err)
	}

	return tasks, total, nil
}

func (r *sqliteTaskRepository) Update(ctx context.Context, task *models.Task) error {
	query := `
		UPDATE tasks
		SET title = ?, description = ?, status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND user_id = ?
	`

	res, err := r.db.ExecContext(ctx, query, task.Title, task.Description, task.Status, task.ID, task.UserID)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to retrieve rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}

	return nil
}

func (r *sqliteTaskRepository) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM tasks
		WHERE id = ?
	`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to retrieve rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}

	return nil
}
