package routers

import (
	"github.com/gofiber/fiber/v2"
	"githup.com/mochop/database"
	"githup.com/mochop/handlers"
	"githup.com/mochop/repositories"
	"githup.com/mochop/services"
)

func SetupAuthRoutes(app *fiber.App) {

	api := app.Group("api")

	auth := api.Group("auth")
	db := database.Database

	userRepository := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepository)
	authHandler := handlers.NewAuthHandler(authService)

	auth.Post("/login", authHandler.Login)

}
