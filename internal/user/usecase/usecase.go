package usecase

import "github.com/example/apis/internal/user"

type Repository interface {
	GetAll() []user.User
	Save(user.User) user.User
}

type UseCase struct {
	repo Repository
}

func (u *UseCase) Save(param1 user.User) any {
	panic("unimplemented")
}

func New(r Repository) *UseCase {
	return &UseCase{repo: r}
}

func (u *UseCase) GetAllUser() []user.User {
	return u.repo.GetAll()
}

func (uc *UseCase) CreateUser(u user.User) user.User {
	return uc.repo.Save(u)
}
