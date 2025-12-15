package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"gotask/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

// MockUserService is a manual mock for the UserService interface
type MockUserService struct {
	CreateUserFunc func(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error)
	GetUserFunc    func(ctx context.Context, id int32) (*models.UserResponse, error)
	ListUsersFunc  func(ctx context.Context) ([]models.UserResponse, error)
	UpdateUserFunc func(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error)
	DeleteUserFunc func(ctx context.Context, id int32) error
}

func (m *MockUserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	if m.CreateUserFunc != nil {
		return m.CreateUserFunc(ctx, req)
	}
	return nil, nil
}

func (m *MockUserService) GetUser(ctx context.Context, id int32) (*models.UserResponse, error) {
	if m.GetUserFunc != nil {
		return m.GetUserFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockUserService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	if m.ListUsersFunc != nil {
		return m.ListUsersFunc(ctx)
	}
	return nil, nil
}

func (m *MockUserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	if m.UpdateUserFunc != nil {
		return m.UpdateUserFunc(ctx, id, req)
	}
	return nil, nil
}

func (m *MockUserService) DeleteUser(ctx context.Context, id int32) error {
	if m.DeleteUserFunc != nil {
		return m.DeleteUserFunc(ctx, id)
	}
	return nil
}

func setupTestApp(mockService *MockUserService) *fiber.App {
	app := fiber.New()
	userHandler := NewUserHandler(mockService)

	api := app.Group("/users")
	api.Post("/", userHandler.CreateUser)
	api.Get("/:id", userHandler.GetUser)
	api.Put("/:id", userHandler.UpdateUser)
	api.Delete("/:id", userHandler.DeleteUser)
	api.Get("/", userHandler.ListUsers)

	return app
}

func TestCreateUser(t *testing.T) {
	mockService := &MockUserService{
		CreateUserFunc: func(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
			return &models.UserResponse{
				ID:   1,
				Name: req.Name,
				DOB:  req.DOB,
				Age:  25,
			}, nil
		},
	}

	app := setupTestApp(mockService)

	reqBody := models.CreateUserRequest{
		Name: "John Doe",
		DOB:  "1998-01-01",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/users/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var userResp models.UserResponse
	json.NewDecoder(resp.Body).Decode(&userResp)
	assert.Equal(t, "John Doe", userResp.Name)
}

func TestGetUser(t *testing.T) {
	mockService := &MockUserService{
		GetUserFunc: func(ctx context.Context, id int32) (*models.UserResponse, error) {
			if id == 1 {
				return &models.UserResponse{ID: 1, Name: "John Doe"}, nil
			}
			return nil, errors.New("not found")
		},
	}

	app := setupTestApp(mockService)

	// Test Found
	req := httptest.NewRequest("GET", "/users/1", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Test Not Found
	req = httptest.NewRequest("GET", "/users/999", nil)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestListUsers(t *testing.T) {
	mockService := &MockUserService{
		ListUsersFunc: func(ctx context.Context) ([]models.UserResponse, error) {
			return []models.UserResponse{
				{ID: 1, Name: "User 1"},
				{ID: 2, Name: "User 2"},
			}, nil
		},
	}

	app := setupTestApp(mockService)

	req := httptest.NewRequest("GET", "/users/", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUpdateUser(t *testing.T) {
	mockService := &MockUserService{
		UpdateUserFunc: func(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
			return &models.UserResponse{ID: id, Name: req.Name}, nil
		},
	}

	app := setupTestApp(mockService)

	reqBody := models.UpdateUserRequest{Name: "Updated Name", DOB: "1999-01-01"}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("PUT", "/users/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestDeleteUser(t *testing.T) {
	mockService := &MockUserService{
		DeleteUserFunc: func(ctx context.Context, id int32) error {
			return nil
		},
	}

	app := setupTestApp(mockService)

	req := httptest.NewRequest("DELETE", "/users/1", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}
