package dtos

import "time"

type RegisterDTO struct {
	Email                string    `validate:"required,email,min=6,max=32"`
	Password             string    `validate:"required"`
	PasswordConfirmation string    `validate:"required"`
	FirstName            string    `validate:"required"`
	LastName             string    `validate:"required"`
	Gender               string    `validate:"required"`
	Birthday             time.Time `validate:"required"`
}
