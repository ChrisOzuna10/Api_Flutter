package data

import (
	"Api_Flutter/config"
	"Api_Flutter/features/subjects/domain"
)

type Repository struct{}

func NewRepository() Repository {
	return Repository{}
}

func (r Repository) Create(s *domain.Subject) error {
	return config.DB.Create(s).Error
}

func (r Repository) GetAll(userID uint) ([]domain.Subject, error) {
	var subjects []domain.Subject
	err := config.DB.Where("user_id = ?", userID).Find(&subjects).Error
	return subjects, err
}

func (r Repository) Update(s *domain.Subject) error {
	return config.DB.Save(s).Error
}

func (r Repository) Delete(id uint) error {
	return config.DB.Delete(&domain.Subject{}, id).Error
}
