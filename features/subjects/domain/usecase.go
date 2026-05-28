package domain

type Repository interface {
	Create(s *Subject) error
	GetAll(userID uint) ([]Subject, error)
	Update(s *Subject) error
	Delete(id uint) error
}

type UseCase struct {
	repo Repository
}

func NewUseCase(r Repository) UseCase {
	return UseCase{r}
}

func (u UseCase) Create(s *Subject) error {
	return u.repo.Create(s)
}

func (u UseCase) GetAll(userID uint) ([]Subject, error) {
	return u.repo.GetAll(userID)
}

func (u UseCase) Update(s *Subject) error {
	return u.repo.Update(s)
}

func (u UseCase) Delete(id uint) error {
	return u.repo.Delete(id)
}
