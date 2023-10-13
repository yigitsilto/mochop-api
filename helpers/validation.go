package helpers

import (
	"github.com/go-playground/validator/v10"
)

func CheckValidation(dto any) error {

	validate := validator.New()
	err := validate.Struct(dto)

	if err != nil {
		return err
	}

	return nil
}
