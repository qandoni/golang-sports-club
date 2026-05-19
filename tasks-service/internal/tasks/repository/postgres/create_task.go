package task_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/qandoni/golang-sports-club/common/domain"
	core_errors "github.com/qandoni/golang-sports-club/common/errors"
	core_postgres_pool "github.com/qandoni/golang-sports-club/common/repository/postgres/pool"
)

func (r *TasksRepository) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO tasks.tasks (title, description, completed, completed_at, author_user_id, created_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, version, title, description, completed, completed_at, author_user_id, created_at;
	`
	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.CompletedAt,
		task.AuthorUserID,
		task.CreatedAt,
	)

	var (
		taskModel TaskModel
	)

	err := row.Scan(
		&taskModel.ID,
		&taskModel.Version,
		&taskModel.Title,
		&taskModel.Description,
		&taskModel.Completed,
		&taskModel.CompletedAt,
		&taskModel.AuthorUserID,
		&taskModel.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrViolatesForeignKey) {
			return domain.Task{}, fmt.Errorf(
				"%v: user with id='%d': %w",
				err,
				task.AuthorUserID,
				core_errors.ErrNotFound,
			)
		}
		return domain.Task{}, fmt.Errorf("scan error: %w", err)
	}

	taskDomain := domain.NewTask(
		taskModel.ID,
		taskModel.Version,
		taskModel.Title,
		taskModel.Description,
		taskModel.Completed,
		taskModel.CompletedAt,
		taskModel.AuthorUserID,
		taskModel.CreatedAt,
	)
	return taskDomain, nil
}
