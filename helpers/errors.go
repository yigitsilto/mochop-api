package helpers

import (
	"errors"
	"github.com/gofiber/fiber/v2"
)

type AppError struct {
	OriginalError error
	ErrorMessage  string
}

func (ae AppError) Error() string {
	return ae.ErrorMessage
}

var (
	Unauthorized        = errors.New("unauthorized")
	ValidationError     = errors.New("validation")
	internelServerError = errors.New("serverError")
)

func ErrorWithCustomMessage(c *fiber.Ctx, appErr AppError) error {
	switch {
	case errors.Is(appErr.OriginalError, Unauthorized):
		return c.Status(401).JSON(fiber.Map{"error": Unauthorized.Error()})
	case errors.Is(appErr.OriginalError, internelServerError):
		return c.Status(500).JSON(fiber.Map{"error": internelServerError.Error()})
	case errors.Is(appErr.OriginalError, ValidationError):
		return c.Status(400).JSON(fiber.Map{"error": appErr.ErrorMessage})
	default:
		return c.Status(500).JSON(fiber.Map{"error": appErr.ErrorMessage})
	}
}
