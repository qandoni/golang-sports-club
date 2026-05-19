package tasks_transport_http

import (
	"time"

	"github.com/qandoni/golang-sports-club/common/domain"
)

type TasksDTOResponse struct {
	ID           int        `json:"ID"`
	Version      int        `json:"version"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	Completed    bool       `json:"completed"`
	CompletedAt  *time.Time `json:"completed_at"`
	AuthorUserID int        `json:"author_user_id"`
	CreatedAt    time.Time  `json:"created_at"`
}

func taskDTOFromDomain(task domain.Task) TasksDTOResponse {
	return TasksDTOResponse{
		ID:           task.ID,
		Version:      task.Version,
		Title:        task.Title,
		Description:  task.Description,
		Completed:    task.Completed,
		CompletedAt:  task.CompletedAt,
		AuthorUserID: task.AuthorUserID,
		CreatedAt:    task.CreatedAt,
	}
}

func taskDTOsFromDomains(tasks []domain.Task) []TasksDTOResponse {
	dtos := make([]TasksDTOResponse, len(tasks))
	for i, task := range tasks {
		dtos[i] = taskDTOFromDomain(task)
	}
	return dtos
}
