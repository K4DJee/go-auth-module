package routes

import (
	"example/auth_module/internal/config"
	"example/auth_module/internal/handlers"
	"example/auth_module/internal/middlewares"
	"example/auth_module/internal/repository"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Auth     *handlers.AuthHandler
	UserRepo repository.UserRepository
}

func SetupRouter(h *Handlers, cfg *config.Config) *gin.Engine {
	router := gin.Default()

	router.POST("/auth/register", h.Auth.Register)
	router.POST("/auth/login", h.Auth.Login)
	router.GET("/auth/user-data", middlewares.AuthMiddleware(
		cfg,
		h.UserRepo,
	),
		h.Auth.UserData,
	)
	router.POST(
		"/auth/refresh",
		middlewares.AuthMiddleware(cfg, h.UserRepo),
		h.Auth.RefreshToken,
	)
	// router.PUT("/auth/update", h.Auth.UpdateUser)
	// router.DELETE("/auth/delete", h.Auth.DeleteUser)

	return router
}
