package repositories

import (
	"githup.com/mochop/entities"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindByEmail(email string) (entities.User, error)
}

type UserRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (u *UserRepositoryImpl) FindByEmail(email string) (entities.User, error) {
	var user entities.User
	err := u.db.Table("users").Where("email =?", email).Find(&user).Error
	return user, err
}
