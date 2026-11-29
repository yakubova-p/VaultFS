package service

import (
	"errors"

	"vaultfs/internal/repository"
	"vaultfs/internal/session"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrConflict           = errors.New("conflict")
	ErrForbidden          = errors.New("forbidden")
	ErrNotFound           = errors.New("not found")
)

type AuthService struct {
	users    *repository.UserRepo
	sessions *session.Store
}

func NewAuthService(users *repository.UserRepo, sessions *session.Store) *AuthService {
	return &AuthService{users: users, sessions: sessions}
}

func (s *AuthService) Register(username, password string) (int, error) {
	id, err := s.users.Create(username, password)
	if err != nil {
		return 0, ErrConflict
	}
	return id, nil
}

func (s *AuthService) Login(username, password string) (string, error) {
	u, err := s.users.FindByUsername(username)
	if err != nil || u.Password != password {
		return "", ErrInvalidCredentials
	}
	return s.sessions.Create(u.ID), nil
}

func (s *AuthService) UserIDByToken(token string) (int, bool) {
	return s.sessions.UserID(token)
}
