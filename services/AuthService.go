package services

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"githup.com/mochop/dtos"
	"githup.com/mochop/entities"
	"githup.com/mochop/helpers"
	"githup.com/mochop/repositories"
	"os"
	"time"
)

type AuthService interface {
	Login(c *fiber.Ctx) (string, error)
	Register(c *fiber.Ctx) error
}

type AuthServiceImpl struct {
	userRepository repositories.UserRepository
}

func NewAuthService(userRepository repositories.UserRepository) AuthService {
	return &AuthServiceImpl{userRepository: userRepository}
}

func (a *AuthServiceImpl) Login(c *fiber.Ctx) (string, error) {
	loginDto := new(dtos.LoginDTO)

	var userEntity entities.User
	var err error
	err = c.BodyParser(loginDto)

	err = helpers.CheckValidation(loginDto)
	if err != nil {
		return "", helpers.AppError{OriginalError: helpers.ValidationError, ErrorMessage: err.Error()}

	}

	userEntity, err = a.userRepository.FindByEmail(loginDto.Email)
	if err != nil {
		return "", helpers.AppError{OriginalError: helpers.Unauthorized, ErrorMessage: err.Error()}

	}

	password := loginDto.Password

	if password != userEntity.Password {
		return "", helpers.AppError{OriginalError: helpers.Unauthorized, ErrorMessage: err.Error()}
	}

	return a.generateToken(userEntity)
}

func (a *AuthServiceImpl) Register(c *fiber.Ctx) error {
	registerDto := new(dtos.RegisterDTO)

	var err error
	err = c.BodyParser(registerDto)

	err = helpers.CheckValidation(registerDto)
	if err != nil {
		return helpers.AppError{OriginalError: helpers.ValidationError, ErrorMessage: err.Error()}
	}

	return nil

}

func (a *AuthServiceImpl) generateToken(userEntity entities.User) (string, error) {
	// Create the Claims
	claims := jwt.MapClaims{
		"name":  userEntity.FirstName + " " + userEntity.LastName,
		"admin": false,
		"exp":   time.Now().Add(time.Hour * 72).Unix(),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as a response.
	t, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", helpers.AppError{OriginalError: helpers.Unauthorized, ErrorMessage: err.Error()}

	}
	return t, nil

}
