package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/EvgeniyKhudyaev/taskV2/internal/validator"
	"github.com/lib/pq"
	"time"
)

type Task struct {
	ID          int64     `json:"id"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	DueDate     time.Time `json:"due_date"`
	AssigneeID  *int64    `json:"assignee_id,omitempty"`
	CreatorID   int64     `json:"creator_id"`
	Tags        []string  `json:"tags"`
	Version     float32   `json:"version"`
}

func ValidateTask(v *validator.Validator, task *Task) {
	v.Check(task.Title != "", "title", "must be provided")
	v.Check(len(task.Title) <= 500, "title", "must not be more than 500 bytes long")
	v.Check(task.Description != "", "description", "must be provided")
	v.Check(task.Status != "", "status", "must be provided")
	v.Check(task.Priority != "", "priority", "must be provided")
	v.Check(validator.In(task.Priority, "low", "medium", "high"), "priority", "must be one of: low, medium, high")
	v.Check(!task.DueDate.IsZero(), "due_date", "must be provided")
	v.Check(task.CreatorID != 0, "creator_id", "must be provided")
	v.Check(task.Tags != nil, "tags", "must be provided")
	v.Check(len(task.Tags) >= 1, "tags", "must contain at least 1 genre")
	v.Check(len(task.Tags) <= 5, "tags", "must not contain more than 5 genres")
	v.Check(validator.Unique(task.Tags), "tags", "must not contain duplicate values")
}

type TaskModel struct {
	DB *sql.DB
}

func (m TaskModel) Insert(task *Task) error {
	query := `
		INSERT INTO tasks (title, description, priority, due_date, assignee_id, creator_id, tags)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, version`

	args := []interface{}{task.Title, task.Description, task.Priority, task.DueDate, task.AssigneeID, task.CreatorID, pq.Array(task.Tags)}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return m.DB.QueryRowContext(ctx, query, args...).Scan(&task.ID, &task.CreatedAt, &task.Version)
}

func (m TaskModel) Get(id int64) (*Task, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT 
		    id, 
		    created_at, 
		    updated_at, 
		    title, 
		    description, 
		    status, 
		    priority, 
		    due_date, 
		    assignee_id, 
		    creator_id, 
		    tags, 
		    version
		FROM tasks
		WHERE id = $1`

	var task Task

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Priority,
		&task.DueDate,
		&task.AssigneeID,
		&task.CreatorID,
		pq.Array(&task.Tags),
		&task.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &task, nil
}

func (m TaskModel) Update(task *Task) error {
	query := `
		UPDATE tasks
		SET 
		    created_at = $1, 
		    updated_at = $2, 
		    title = $3, 
		    description = $4, 
		    status = $5, 
		    priority = $6, 
		    due_date = $7, 
		    assignee_id = $8, 
		    creator_id = $9, 
		    tags = $10, 
		    version = version + 1
		WHERE id = $11 AND version = $12
		RETURNING version`

	args := []interface{}{
		task.CreatedAt,
		task.UpdatedAt,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
		task.AssigneeID,
		task.CreatorID,
		pq.Array(&task.Tags),
		task.ID,
		task.Version,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&task.Version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrEditConflict
		default:
			return err
		}
	}

	return nil
}

func (m TaskModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `
		DELETE FROM tasks
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m TaskModel) GetAll(title string, status string, priority string, tags []string, filters Filters) ([]*Task, Metadata, error) {
	query := fmt.Sprintf(`
		SELECT 
		    count(*) OVER(),
		    id, 
		    created_at, 
		    updated_at, 
		    title, 
		    description, 
		    status, 
		    priority, 
		    due_date, 
		    assignee_id, 
		    creator_id, 
		    tags, 
		    version
		FROM tasks
		WHERE (to_tsvector('simple', title) @@ plainto_tsquery('simple', $1) OR $1 = '')
		AND (LOWER(status) = LOWER($2) OR $2 = '')
		AND (LOWER(priority) = LOWER($3) OR $3 = '')
		AND (tasks.tags @> $4 OR $4 = '{}')
		ORDER BY %s %s, id ASC
		LIMIT $5 OFFSET $6`, filters.sortColumn(), filters.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []interface{}{title, status, priority, pq.Array(tags), filters.limit(), filters.offset()}

	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}

	defer rows.Close()

	totalRecords := 0
	tasks := []*Task{}

	for rows.Next() {
		var task Task

		err := rows.Scan(
			&totalRecords,
			&task.ID,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Priority,
			&task.DueDate,
			&task.AssigneeID,
			&task.CreatorID,
			pq.Array(&task.Tags),
			&task.Version,
		)

		if err != nil {
			return nil, Metadata{}, err
		}

		tasks = append(tasks, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return tasks, metadata, nil
}

type MockTaskModel struct{}

func (m MockTaskModel) Insert(task *Task) error {
	// Mock the action...
	return nil
}

func (m MockTaskModel) Get(id int64) (*Task, error) {
	// Mock the action...
	return nil, nil
}

func (m MockTaskModel) Update(task *Task) error {
	// Mock the action...
	return nil
}

func (m MockTaskModel) Delete(id int64) error {
	// Mock the action...
	return nil
}

func (m MockTaskModel) GetAll(title string, status string, priority string, tags []string, filters Filters) ([]*Task, Metadata, error) {
	return nil, Metadata{}, nil
}
