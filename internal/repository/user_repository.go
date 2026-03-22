package repository

import (
	"context"
	"example/auth_module/internal/models"
)

type UserRepository interface {
	FindById(ctx context.Context, id string) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id string) error
	SaveRefreshToken(ctx context.Context, refreshToken *models.RefreshToken) error
	FindRefreshTokenByUserId(ctx context.Context, userID string) (*models.RefreshToken, error)
	// CreateRefreshToken(ctx context.Context)
}
