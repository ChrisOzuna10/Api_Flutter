package data

import (
	"Api_Flutter/config"
	"Api_Flutter/features/auth/domain"
)

type Repository struct{}

func NewRepository() Repository {
	return Repository{}
}

func (r Repository) Create(user *domain.User) error {
	return config.DB.Create(user).Error
}

func (r Repository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := config.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}
