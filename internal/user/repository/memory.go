package repository

import (
	
		"github.com/example/apis/internal/user"
)

type InMemory struct {
	users  []user.User
	nextID int
}

func NewInMemory() *InMemory {
	return &InMemory{
		users:  []user.User{},
		nextID: 1,
	}
}

func (r *InMemory) GetAll() []user.User {
	return r.users
}

func (r *InMemory) Save(u user.User) user.User {
	u.ID = r.nextID
	r.nextID++
	r.users = append(r.users, u)
	return u
}
