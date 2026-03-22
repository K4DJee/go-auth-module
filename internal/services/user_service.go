package services

import (
	"context"
	"errors"
	"example/auth_module/internal/config"
	"example/auth_module/internal/models"
	"example/auth_module/internal/repository"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

func NewUserService(userRepo repository.UserRepository, cfg *config.Config) *UserService {
	return &UserService{userRepo: userRepo, cfg: cfg}
}

func (s *UserService) Register(
	ctx context.Context, email, password, name, surname string, age int, birthdate time.Time,
) (string, string, error) {
	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", err
	}
	if existing != nil {
		return "", "", errors.New("User already exists")
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return "", "", errors.New("Error creating user")
	}

	newUser := &models.User{
		Email:     email,
		Password:  &hashedPassword,
		Name:      name,
		Surname:   surname,
		Age:       &age,
		Birthdate: &birthdate,
	}

	user, err := s.userRepo.Create(ctx, newUser)
	if err != nil {
		return "", "", errors.New("Error creating user")
	}

	accessToken, err := GenAccessToken(user.ID.String(), s.cfg)
	if err != nil {
		return "", "", err
	}

	refreshTokenStr, refreshToken, err := GenRefreshToken(user.ID.String(), s.cfg)
	if err != nil {
		return "", "", err
	}

	err = s.userRepo.SaveRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshTokenStr, err
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, string, error) {
	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", err
	}
	if existing == nil {
		return "", "", errors.New("User not exist")
	}

	if existing.Password == nil || comparePasswords(password, *existing.Password) != nil {
		return "", "", errors.New("Invalid credentials")
	}

	accessToken, err := GenAccessToken(existing.ID.String(), s.cfg)
	if err != nil {
		return "", "", err
	}

	refreshTokenStr, refreshToken, err := GenRefreshToken(existing.ID.String(), s.cfg)
	if err != nil {
		return "", "", err
	}

	err = s.userRepo.SaveRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshTokenStr, nil

}

func (s *UserService) UserData(ctx context.Context, tokenStr string) {

}

func (s *UserService) RefreshToken(ctx context.Context, tokenStr string) (string, error) {

	claims, err := ParseRefreshToken(tokenStr, s.cfg)
	if err != nil {
		return "", err
	}

	refreshToken, err := s.userRepo.FindRefreshTokenByUserId(ctx, claims.UserID)
	if err != nil {
		return "", nil
	}

	accessToken, err := GenAccessToken(refreshToken.UserID.String(), s.cfg)
	if err != nil {
		return "", nil
	}

	return accessToken, nil

}

func (s *UserService) UpdateUser() {

}

func (s *UserService) DeleteUser() {

}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func comparePasswords(candidatePassword, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(candidatePassword))
}

func (s *UserService) GetConfig() *config.Config {
	return s.cfg
}
