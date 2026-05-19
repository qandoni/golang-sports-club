package users_transport_http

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

/* ---------------- MOCK ---------------- */

type MockUsersService struct {
	mock.Mock
}

func (m *MockUsersService) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	args := m.Called(ctx, user)
	return args.Get(0).(domain.User), args.Error(1)
}

func (m *MockUsersService) GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]domain.User), args.Error(1)
}

func (m *MockUsersService) GetUser(ctx context.Context, id int) (domain.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.User), args.Error(1)
}

func (m *MockUsersService) DeleteUser(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUsersService) PatchUser(ctx context.Context, id int, patch domain.UserPatch) (domain.User, error) {
	args := m.Called(ctx, id, patch)
	return args.Get(0).(domain.User), args.Error(1)
}

/* ---------------- LOGGER FIX ---------------- */

func testLogger(t *testing.T) *core_logger.Logger {
	t.Helper()

	l, err := core_logger.NewLogger(core_logger.Config{
		Level:  "debug",
		Folder: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func reqWithLogger(t *testing.T, r *http.Request) *http.Request {
	t.Helper()

	log := testLogger(t)
	ctx := core_logger.ToContext(r.Context(), log)

	return r.WithContext(ctx)
}

/* ---------------- CREATE USER ---------------- */

func TestCreateUser_Success(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	phone := "+79999999999"

	reqBody := CreateUserRequest{
		FullName:    "Ivan Ivanov",
		PhoneNumber: &phone,
	}

	b, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(b))
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	expected := domain.User{
		ID:          1,
		FullName:    reqBody.FullName,
		PhoneNumber: reqBody.PhoneNumber,
	}

	mockSvc.
		On("CreateUser", mock.Anything, mock.Anything).
		Return(expected, nil)

	h.CreateUser(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	mockSvc.AssertExpectations(t)
}

func TestCreateUser_InvalidRequest(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer([]byte(`{}`)))
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	h.CreateUser(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	mockSvc.AssertNotCalled(t, "CreateUser")
}

func TestCreateUser_ServiceError(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	reqBody := CreateUserRequest{
		FullName: "Ivan Ivanov",
	}

	b, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(b))
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	mockSvc.
		On("CreateUser", mock.Anything, mock.Anything).
		Return(domain.User{}, errors.New("err"))

	h.CreateUser(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	mockSvc.AssertExpectations(t)
}

/* ---------------- GET USER ---------------- */

func TestGetUser_Success(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	req.SetPathValue("id", "1")
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	expected := domain.User{
		ID:       1,
		FullName: "Ivan",
	}

	mockSvc.
		On("GetUser", mock.Anything, 1).
		Return(expected, nil)

	h.GetUser(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockSvc.AssertExpectations(t)
}

func TestGetUser_InvalidID(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/users/abc", nil)
	req.SetPathValue("id", "abc")
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	// IMPORTANT: id becomes 0
	mockSvc.
		On("GetUser", mock.Anything, 0).
		Return(domain.User{}, errors.New("invalid id"))

	h.GetUser(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	mockSvc.AssertExpectations(t)
}

/* ---------------- DELETE USER ---------------- */

func TestDeleteUser_Success(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)
	req.SetPathValue("id", "1")
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	mockSvc.
		On("DeleteUser", mock.Anything, 1).
		Return(nil)

	h.DeleteUser(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	mockSvc.AssertExpectations(t)
}

func TestDeleteUser_InvalidID(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodDelete, "/users/abc", nil)
	req.SetPathValue("id", "abc")
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	mockSvc.
		On("DeleteUser", mock.Anything, 0).
		Return(errors.New("invalid id"))

	h.DeleteUser(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	mockSvc.AssertExpectations(t)
}

/* ---------------- GET USERS ---------------- */

func TestGetUsers_Success(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/users?limit=10&offset=0", nil)
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	expected := []domain.User{
		{ID: 1, FullName: "A"},
		{ID: 2, FullName: "B"},
	}

	mockSvc.
		On("GetUsers", mock.Anything, mock.Anything, mock.Anything).
		Return(expected, nil)

	h.GetUsers(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockSvc.AssertExpectations(t)
}

func TestGetUsers_InvalidQuery(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/users?limit=bad", nil)
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	h.GetUsers(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	mockSvc.AssertNotCalled(t, "GetUsers")
}

/* ---------------- PATCH USER ---------------- */

func TestPatchUser_Success(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	body := []byte(`{
		"full_name": "Ivan Updated",
		"phone_number": "+79999999999"
	}`)

	req := httptest.NewRequest(http.MethodPatch, "/users/1", bytes.NewBuffer(body))
	req.SetPathValue("id", "1")
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	mockSvc.
		On("PatchUser",
			mock.Anything,
			1,
			mock.MatchedBy(func(p domain.UserPatch) bool {
				return true
			}),
		).
		Return(domain.User{ID: 1}, nil)

	h.PatchUser(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockSvc.AssertExpectations(t)
}

func TestPatchUser_InvalidID(t *testing.T) {
	mockSvc := new(MockUsersService)
	h := NewUsersHTTPHandler(mockSvc)

	req := httptest.NewRequest(http.MethodPatch, "/users/abc", bytes.NewBuffer([]byte(`{}`)))
	req.SetPathValue("id", "abc")
	req = reqWithLogger(t, req)

	rec := httptest.NewRecorder()

	mockSvc.
		On("PatchUser", mock.Anything, 0, mock.Anything).
		Return(domain.User{}, errors.New("invalid id"))

	h.PatchUser(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	mockSvc.AssertExpectations(t)
}

/* ---------------- HELPERS ---------------- */

func ptr(s string) *string {
	return &s
}
