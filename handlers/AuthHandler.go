package handlers

import (
	"github.com/gofiber/fiber/v2"
	"githup.com/mochop/helpers"
	"githup.com/mochop/services"
)

type AuthHandler struct {
	service services.AuthService
}

func NewAuthHandler(service services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (a *AuthHandler) Login(c *fiber.Ctx) error {

	response, err := a.service.Login(c)

	if err != nil {
		return helpers.ErrorWithCustomMessage(c, helpers.AppError{OriginalError: helpers.ValidationError, ErrorMessage: err.Error()})
	}

	return c.JSON(fiber.Map{"token": response})

}

func (a *AuthHandler) Register(c *fiber.Ctx) error {

	response, err := a.service.Login(c)

	if err != nil {
		return helpers.ErrorWithCustomMessage(c, helpers.AppError{OriginalError: helpers.ValidationError, ErrorMessage: err.Error()})
	}

	return c.JSON(fiber.Map{"token": response})

}
