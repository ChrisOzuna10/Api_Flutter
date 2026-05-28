package domain

import "golang.org/x/crypto/bcrypt"

type Repository interface {
	Create(user *User) error
	FindByEmail(email string) (*User, error)
}

type UseCase struct {
	repo Repository
}

func NewUseCase(r Repository) UseCase {
	return UseCase{r}
}

func (u UseCase) Register(name, email, password string) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 14)

	user := User{
		Name:     name,
		Email:    email,
		Password: string(hash),
	}

	return u.repo.Create(&user)
}

func (u UseCase) Login(email, password string) (*User, error) {
	user, err := u.repo.FindByEmail(email)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, err
	}

	user.Password = ""

	return user, nil
}
