package task_postgres_repository

import (
	"time"

	"github.com/qandoni/golang-sports-club/common/domain"
)

type TaskModel struct {
	ID           int
	Version      int
	Title        string
	Description  *string
	Completed    bool
	CompletedAt  *time.Time
	AuthorUserID int
	CreatedAt    time.Time
}

func taskDomainFromModel(taskModel TaskModel) domain.Task {
	return domain.NewTask(
		taskModel.ID,
		taskModel.Version,
		taskModel.Title,
		taskModel.Description,
		taskModel.Completed,
		taskModel.CompletedAt,
		taskModel.AuthorUserID,
		taskModel.CreatedAt,
	)
}

func taskDomainsFromModels(taskModels []TaskModel) []domain.Task {
	domains := make([]domain.Task, len(taskModels))
	for i, model := range taskModels {
		domains[i] = taskDomainFromModel(model)
	}
	return domains
}
