package handlers

import (
	"github.com/gofiber/fiber/v2"
	"githup.com/mochop/services"
)

type AuthHandler struct {
	service services.AuthService
}

func NewAuthHandler(service services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (a *AuthHandler) Login(c *fiber.Ctx) error {

	token, err := a.service.Login(c)
	if err != nil {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	return c.JSON(fiber.Map{"token": token})
}
