package tasks_service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/qandoni/golang-sports-club/common/domain"
	core_errors "github.com/qandoni/golang-sports-club/common/errors"
	tasks_service "github.com/qandoni/golang-sports-club/tasks-service/internal/tasks/service"
)

type MockTasksRepository struct {
	mock.Mock
}

func (m *MockTasksRepository) CreateTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	args := m.Called(ctx, task)
	return args.Get(0).(domain.Task), args.Error(1)
}

func (m *MockTasksRepository) GetTasks(ctx context.Context, userID *int, limit *int, offset *int) ([]domain.Task, error) {
	args := m.Called(ctx, userID, limit, offset)
	return args.Get(0).([]domain.Task), args.Error(1)
}

func (m *MockTasksRepository) GetTask(ctx context.Context, id int) (domain.Task, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.Task), args.Error(1)
}

func (m *MockTasksRepository) DeleteTask(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTasksRepository) PatchTask(ctx context.Context, id int, task domain.Task) (domain.Task, error) {
	args := m.Called(ctx, id, task)
	return args.Get(0).(domain.Task), args.Error(1)
}

type MockUsersClient struct {
	mock.Mock
}

func (m *MockUsersClient) GetUser(ctx context.Context, userID int) (domain.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(domain.User), args.Error(1)
}

func TestCreateTask_Success(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	mockUsers := new(MockUsersClient)
	svc := tasks_service.NewTasksService(mockRepo, mockUsers)

	inputTask := domain.NewTaskUninitialized("Valid", nil, 1)
	expectedTask := inputTask
	expectedTask.ID = 1

	mockUsers.On("GetUser", mock.Anything, 1).Return(domain.User{ID: 1}, nil)
	mockRepo.On("CreateTask", mock.Anything, mock.AnythingOfType("domain.Task")).
		Return(expectedTask, nil)

	result, err := svc.CreateTask(context.Background(), inputTask)

	assert.NoError(t, err)
	assert.Equal(t, expectedTask, result)
	mockRepo.AssertExpectations(t)
	mockUsers.AssertExpectations(t)
}

func TestCreateTask_ValidationError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	mockUsers := new(MockUsersClient)
	svc := tasks_service.NewTasksService(mockRepo, mockUsers)

	invalidTask := domain.NewTaskUninitialized("", nil, 1)
	_, err := svc.CreateTask(context.Background(), invalidTask)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validate task domain")
	mockUsers.AssertNotCalled(t, "GetUser")
	mockRepo.AssertNotCalled(t, "CreateTask")
}

func TestCreateTask_UserNotFound(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	mockUsers := new(MockUsersClient)
	svc := tasks_service.NewTasksService(mockRepo, mockUsers)

	inputTask := domain.NewTaskUninitialized("Task", nil, 1)
	mockUsers.On("GetUser", mock.Anything, 1).
		Return(domain.User{}, core_errors.ErrNotFound)

	_, err := svc.CreateTask(context.Background(), inputTask)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "get user from users-service database")
	mockRepo.AssertNotCalled(t, "CreateTask")
	mockUsers.AssertExpectations(t)
}

func TestCreateTask_RepositoryError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	mockUsers := new(MockUsersClient)
	svc := tasks_service.NewTasksService(mockRepo, mockUsers)

	inputTask := domain.NewTaskUninitialized("Task", nil, 1)
	mockUsers.On("GetUser", mock.Anything, 1).Return(domain.User{ID: 1}, nil)
	mockRepo.On("CreateTask", mock.Anything, mock.Anything).
		Return(domain.Task{}, errors.New("db error"))

	_, err := svc.CreateTask(context.Background(), inputTask)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "create task")
	mockUsers.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetTasks_SuccessNoParams(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	mockUsers := new(MockUsersClient)
	svc := tasks_service.NewTasksService(mockRepo, mockUsers)

	expected := []domain.Task{
		{ID: 1, Title: "Task1"},
		{ID: 2, Title: "Task2"},
	}
	mockRepo.On("GetTasks", mock.Anything,
		(*int)(nil), (*int)(nil), (*int)(nil)).
		Return(expected, nil)

	tasks, err := svc.GetTasks(context.Background(), nil, nil, nil)

	assert.NoError(t, err)
	assert.Equal(t, expected, tasks)
	mockRepo.AssertExpectations(t)
}

func TestGetTasks_SuccessWithParams(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	userID := 1
	limit := 5
	offset := 0
	expected := []domain.Task{{ID: 1, Title: "Task1"}}

	mockRepo.On("GetTasks", mock.Anything, &userID, &limit, &offset).
		Return(expected, nil)

	tasks, err := svc.GetTasks(context.Background(), &userID, &limit, &offset)

	assert.NoError(t, err)
	assert.Equal(t, expected, tasks)
	mockRepo.AssertExpectations(t)
}

func TestGetTasks_NegativeLimit(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	negativeLimit := -1
	_, err := svc.GetTasks(context.Background(), nil, &negativeLimit, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "limit must be non-negative")
	mockRepo.AssertNotCalled(t, "GetTasks")
}

func TestGetTasks_NegativeOffset(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	negativeOffset := -5
	_, err := svc.GetTasks(context.Background(), nil, nil, &negativeOffset)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "offset must be non-negative")
	mockRepo.AssertNotCalled(t, "GetTasks")
}

func TestGetTasks_RepositoryError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	mockRepo.On("GetTasks", mock.Anything,
		(*int)(nil), (*int)(nil), (*int)(nil)).
		Return([]domain.Task{}, errors.New("db error"))

	tasks, err := svc.GetTasks(context.Background(), nil, nil, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "get tasks from repository")
	assert.Empty(t, tasks)
	mockRepo.AssertExpectations(t)
}

func TestGetTask_Success(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	expected := domain.Task{ID: 1, Title: "Task1"}
	mockRepo.On("GetTask", mock.Anything, 1).Return(expected, nil)

	result, err := svc.GetTask(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	mockRepo.AssertExpectations(t)
}

func TestGetTask_RepositoryError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	mockRepo.On("GetTask", mock.Anything, 1).Return(domain.Task{}, errors.New("not found"))

	_, err := svc.GetTask(context.Background(), 1)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "get task from repository")
	mockRepo.AssertExpectations(t)
}

func TestDeleteTask_Success(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	mockRepo.On("DeleteTask", mock.Anything, 1).Return(nil)

	err := svc.DeleteTask(context.Background(), 1)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteTask_RepositoryError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	mockRepo.On("DeleteTask", mock.Anything, 1).Return(errors.New("db error"))

	err := svc.DeleteTask(context.Background(), 1)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delete task from repository")
	mockRepo.AssertExpectations(t)
}

func TestPatchTask_Success(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	patch := domain.NewTaskPatch(
		domain.Nullable[string]{Set: true, Value: stringPtr("New Title")},
		domain.Nullable[string]{Set: false},
		domain.Nullable[bool]{Set: false},
	)

	existingTask := domain.Task{ID: 1, Title: "Old Title", AuthorUserID: 1}
	expectedPatched := existingTask
	expectedPatched.Title = "New Title"

	mockRepo.On("GetTask", mock.Anything, 1).Return(existingTask, nil)
	mockRepo.On("PatchTask", mock.Anything, 1, expectedPatched).
		Return(expectedPatched, nil)

	result, err := svc.PatchTask(context.Background(), 1, patch)

	assert.NoError(t, err)
	assert.Equal(t, expectedPatched, result)
	mockRepo.AssertExpectations(t)
}

func TestPatchTask_GetTaskError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	patch := domain.NewTaskPatch(
		domain.Nullable[string]{Set: true, Value: stringPtr("Title")},
		domain.Nullable[string]{Set: false},
		domain.Nullable[bool]{Set: false},
	)

	mockRepo.On("GetTask", mock.Anything, 1).Return(domain.Task{}, errors.New("db error"))

	_, err := svc.PatchTask(context.Background(), 1, patch)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "get task")
	mockRepo.AssertExpectations(t)
}

func TestPatchTask_ApplyPatchError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	patch := domain.NewTaskPatch(
		domain.Nullable[string]{Set: false},
		domain.Nullable[string]{Set: false},
		domain.Nullable[bool]{Set: true, Value: boolPtr(true)},
	)

	existingTask := domain.Task{ID: 1, Completed: false, CompletedAt: nil}
	mockRepo.On("GetTask", mock.Anything, 1).Return(existingTask, nil)

	_, err := svc.PatchTask(context.Background(), 1, patch)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "apply task patch")
	mockRepo.AssertExpectations(t)
	mockRepo.AssertNotCalled(t, "PatchTask")
}

func TestPatchTask_PatchRepositoryError(t *testing.T) {
	mockRepo := new(MockTasksRepository)
	svc := tasks_service.NewTasksService(mockRepo, nil)

	patch := domain.NewTaskPatch(
		domain.Nullable[string]{Set: true, Value: stringPtr("Title")},
		domain.Nullable[string]{Set: false},
		domain.Nullable[bool]{Set: false},
	)

	existingTask := domain.Task{ID: 1, Title: "Old", AuthorUserID: 1}
	patchedTask := existingTask
	patchedTask.Title = "Title"

	mockRepo.On("GetTask", mock.Anything, 1).Return(existingTask, nil)
	mockRepo.On("PatchTask", mock.Anything, 1, patchedTask).
		Return(domain.Task{}, errors.New("db error"))

	_, err := svc.PatchTask(context.Background(), 1, patch)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "patch user")
	mockRepo.AssertExpectations(t)
}

func stringPtr(s string) *string {
	return &s
}
func boolPtr(b bool) *bool {
	return &b
}
