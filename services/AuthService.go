package services

import (
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"githup.com/mochop/entities"
	"githup.com/mochop/repositories"
	"time"
)

type AuthService interface {
	Login(c *fiber.Ctx) (string, error)
}

type AuthServiceImpl struct {
	userRepository repositories.UserRepository
}

func NewAuthService(userRepository repositories.UserRepository) AuthService {
	return &AuthServiceImpl{userRepository: userRepository}
}

func (a *AuthServiceImpl) Login(c *fiber.Ctx) (string, error) {
	email := c.FormValue("email")
	password := c.FormValue("password")
	var userEntity entities.User
	var err error

	userEntity, err = a.userRepository.FindByEmail(email)
	if err != nil {
		return "", err
	}

	if password != userEntity.Password {
		return "", errors.New("unauthorized")
	}

	// Create the Claims
	claims := jwt.MapClaims{
		"name":  userEntity.FirstName + " " + userEntity.LastName,
		"admin": false,
		"exp":   time.Now().Add(time.Hour * 72).Unix(),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as response.
	t, err := token.SignedString([]byte("secret"))

	return t, err
}
