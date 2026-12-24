package service

import "errors"

// User — доменная модель пользователя.
type User struct {
	ID    int64
	Email string
}

// ErrNotFound — пользователь не найден.
var ErrNotFound = errors.New("not found")

// UserRepo — контракт репозитория.
// Интерфейс позволяет подставить стаб в тестах и изолировать сервис от БД.
type UserRepo interface {
	ByEmail(email string) (User, error)
}
