package task_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/qandoni/golang-sports-club/common/domain"
	core_errors "github.com/qandoni/golang-sports-club/common/errors"
	core_postgres_pool "github.com/qandoni/golang-sports-club/common/repository/postgres/pool"
)

func (r *TasksRepository) PatchTask(
	ctx context.Context,
	id int,
	task domain.Task,
) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE tasks.tasks
	SET 
		title=$1,
		description=$2,
		completed=$3,
		completed_at=$4,
		version=version + 1
	WHERE id=$5 AND version=$6
	RETURNING id, version, title, description, completed, completed_at, author_user_id, created_at;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.CompletedAt,
		id,
		task.Version,
	)

	var taskModel TaskModel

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
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Task{}, fmt.Errorf(
				"task with id='%d' concurrently accessed: %w",
				id,
				core_errors.ErrConflict,
			)
		}
		return domain.Task{}, fmt.Errorf("scan error: %w", err)
	}

	taskDomain := taskDomainFromModel(taskModel)

	return taskDomain, nil
}
