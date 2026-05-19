package tasks_transport_http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/qandoni/golang-sports-club/common/domain"
	core_logger "github.com/qandoni/golang-sports-club/common/logger"
)

type MockTaskService struct {
	mock.Mock
}

func (m *MockTaskService) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	args := m.Called(ctx, task)

	taskResult, _ := args.Get(0).(domain.Task)

	return taskResult, args.Error(1)
}

func (m *MockTaskService) GetTasks(
	ctx context.Context,
	userID *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	args := m.Called(ctx, userID, limit, offset)

	tasks, _ := args.Get(0).([]domain.Task)

	return tasks, args.Error(1)
}

func (m *MockTaskService) GetTask(
	ctx context.Context,
	id int,
) (domain.Task, error) {
	args := m.Called(ctx, id)

	task, _ := args.Get(0).(domain.Task)

	return task, args.Error(1)
}

func (m *MockTaskService) DeleteTask(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)

	return args.Error(0)
}

func (m *MockTaskService) PatchTask(
	ctx context.Context,
	id int,
	patch domain.TaskPatch,
) (domain.Task, error) {
	args := m.Called(ctx, id, patch)

	task, _ := args.Get(0).(domain.Task)

	return task, args.Error(1)
}

func testLogger(t *testing.T) *core_logger.Logger {
	t.Helper()

	logger, err := core_logger.NewLogger(core_logger.Config{
		Level:  "debug",
		Folder: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("failed to create logger: %v", err)
	}

	return logger
}

func requestWithLogger(
	t *testing.T,
	req *http.Request,
) *http.Request {
	t.Helper()

	logger := testLogger(t)

	ctx := core_logger.ToContext(
		req.Context(),
		logger,
	)

	return req.WithContext(ctx)
}

func TestCreateTask_Success(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	description := "test description"

	requestBody := CreateTaskRequest{
		Title:        "test title",
		Description:  &description,
		AuthorUserID: 1,
	}

	bodyBytes, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		bytes.NewBuffer(bodyBytes),
	)

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	expectedTask := domain.Task{
		ID:           1,
		Title:        requestBody.Title,
		Description:  requestBody.Description,
		AuthorUserID: requestBody.AuthorUserID,
	}

	mockService.
		On(
			"CreateTask",
			mock.Anything,
			mock.MatchedBy(func(task domain.Task) bool {
				return task.Title == requestBody.Title
			}),
		).
		Return(expectedTask, nil)

	handler.CreateTask(recorder, req)

	assert.Equal(t, http.StatusCreated, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestCreateTask_InvalidRequest(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		bytes.NewBuffer([]byte(`{}`)),
	)

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	handler.CreateTask(recorder, req)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)

	mockService.AssertNotCalled(t, "CreateTask")
}

func TestCreateTask_ServiceError(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	requestBody := CreateTaskRequest{
		Title:        "test",
		AuthorUserID: 1,
	}

	bodyBytes, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(
		http.MethodPost,
		"/tasks",
		bytes.NewBuffer(bodyBytes),
	)

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	mockService.
		On(
			"CreateTask",
			mock.Anything,
			mock.Anything,
		).
		Return(domain.Task{}, errors.New("service error"))

	handler.CreateTask(recorder, req)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestGetTask_Success(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks/1",
		nil,
	)

	req.SetPathValue("id", "1")

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	expectedTask := domain.Task{
		ID:    1,
		Title: "test task",
	}

	mockService.
		On("GetTask", mock.Anything, 1).
		Return(expectedTask, nil)

	handler.GetTask(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestGetTask_InvalidID(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks/abc",
		nil,
	)

	req.SetPathValue("id", "abc")

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	mockService.
		On("GetTask", mock.Anything, 0).
		Return(domain.Task{}, errors.New("invalid id"))

	handler.GetTask(recorder, req)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestGetTask_ServiceError(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks/1",
		nil,
	)

	req.SetPathValue("id", "1")

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	mockService.
		On("GetTask", mock.Anything, 1).
		Return(domain.Task{}, errors.New("not found"))

	handler.GetTask(recorder, req)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestGetTasks_Success(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks?limit=10&offset=0",
		nil,
	)

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	expectedTasks := []domain.Task{
		{
			ID:    1,
			Title: "task 1",
		},
		{
			ID:    2,
			Title: "task 2",
		},
	}

	mockService.
		On(
			"GetTasks",
			mock.Anything,
			(*int)(nil),
			mock.Anything,
			mock.Anything,
		).
		Return(expectedTasks, nil)

	handler.GetTasks(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestGetTasks_InvalidQuery(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/tasks?limit=invalid",
		nil,
	)

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	handler.GetTasks(recorder, req)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)

	mockService.AssertNotCalled(t, "GetTasks")
}

func TestDeleteTask_Success(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/1",
		nil,
	)

	req.SetPathValue("id", "1")

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	mockService.
		On("DeleteTask", mock.Anything, 1).
		Return(nil)

	handler.DeleteTask(recorder, req)

	assert.Equal(t, http.StatusNoContent, recorder.Code)

	mockService.AssertExpectations(t)
}

func TestDeleteTask_ServiceError(t *testing.T) {
	mockService := new(MockTaskService)
	handler := NewTasksHTTPHandler(mockService)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/tasks/1",
		nil,
	)

	req.SetPathValue("id", "1")

	req = requestWithLogger(t, req)

	recorder := httptest.NewRecorder()

	mockService.
		On("DeleteTask", mock.Anything, 1).
		Return(errors.New("service error"))

	handler.DeleteTask(recorder, req)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)

	mockService.AssertExpectations(t)
}
