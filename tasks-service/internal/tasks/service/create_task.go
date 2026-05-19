package tasks_service

import (
	"context"
	"fmt"

	"github.com/qandoni/golang-sports-club/common/domain"
	core_errors "github.com/qandoni/golang-sports-club/common/errors"
)

func (s *TasksService) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	if err := task.Validate(); err != nil {
		return domain.Task{}, fmt.Errorf("validate task domain: %w", err)
	}

	_, err := s.usersClient.GetUser(ctx, task.AuthorUserID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("get user from users-service database: %w", core_errors.ErrNotFound)
	}

	task, err = s.tasksRepository.CreateTask(ctx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("create task: %w", err)
	}

	return task, nil
}
