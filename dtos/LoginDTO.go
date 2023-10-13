package dtos

type LoginDTO struct {
	Email    string `validate:"required,email,min=6,max=32"`
	Password string `validate:"required"`
}
