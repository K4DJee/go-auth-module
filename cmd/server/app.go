package main

import (
	"example/auth_module/internal/config"
	"example/auth_module/internal/database"
	"example/auth_module/internal/handlers"
	"example/auth_module/internal/models"
	"example/auth_module/internal/repository"
	"example/auth_module/internal/routes"
	"example/auth_module/internal/services"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)
	db.AutoMigrate(&models.User{}, &models.RefreshToken{})
	userRepo := repository.NewGormUserRepo(db)
	userService := services.NewUserService(userRepo, cfg)

	handlers := routes.Handlers{
		Auth:     handlers.NewAuthHandler(userService),
		UserRepo: userRepo,
	}

	router := routes.SetupRouter(&handlers, cfg)
	router.Run(":" + cfg.ServerPort)

}
