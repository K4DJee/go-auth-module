package main

import (
	"context"
	"example/auth_module/internal/config"
	"example/auth_module/internal/handlers"
	"example/auth_module/internal/models"
	"example/auth_module/internal/routes"
	"example/auth_module/internal/services"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUserRepo struct {
	mock.Mock
}

// моки
func (m *MockUserRepo) FindById(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepo) Create(ctx context.Context, user *models.User) (*models.User, error) {
	args := m.Called(ctx, user)
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepo) Update(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepo) SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockUserRepo) FindRefreshTokenByUserId(ctx context.Context, userID string) (*models.RefreshToken, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RefreshToken), args.Error(1)
}

func TestRegisterHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockRepo := new(MockUserRepo)
	cfg := &config.Config{}

	service := services.NewUserService(mockRepo, cfg)

	h := routes.Handlers{
		Auth:     handlers.NewAuthHandler(service),
		UserRepo: mockRepo,
	}

	router := routes.SetupRouter(&h, cfg)

	body := `{
		"email": "test@mail.com",
		"password": "12345678",
		"name": "sda1",
		"surname": "21dsa",
		"age": 21,
		"birthdate": "2026-03-16T15:00:00Z"
	}`

	req, _ := http.NewRequest("POST", "/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	mockRepo.On("FindByEmail", mock.Anything, "test@mail.com").
		Return(nil, nil)

	mockRepo.On("Create", mock.Anything, mock.Anything).
		Return(&models.User{ID: uuid.New()}, nil)

	mockRepo.On("SaveRefreshToken", mock.Anything, mock.Anything).
		Return(nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
