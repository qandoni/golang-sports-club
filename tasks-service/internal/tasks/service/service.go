package tasks_service

import (
	"context"

	"github.com/qandoni/golang-sports-club/common/domain"
)

type TasksService struct {
	tasksRepository TasksRepository
	usersClient     UsersClient
}

type UsersClient interface {
	GetUser(
		ctx context.Context,
		userID int,
	) (domain.User, error)
}

type TasksRepository interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)
	GetTasks(
		ctx context.Context,
		userID *int,
		limit *int,
		offset *int,
	) ([]domain.Task, error)
	GetTask(
		ctx context.Context,
		id int,
	) (domain.Task, error)
	DeleteTask(
		ctx context.Context,
		id int,
	) error
	PatchTask(
		ctx context.Context,
		id int,
		task domain.Task,
	) (domain.Task, error)
}

func NewTasksService(
	TasksRepository TasksRepository,
	usersClient UsersClient,
) *TasksService {
	return &TasksService{
		tasksRepository: TasksRepository,
		usersClient:     usersClient,
	}
}
