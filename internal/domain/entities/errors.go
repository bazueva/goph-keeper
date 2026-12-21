package entities

import "errors"

var (
	// ErrInvalidLogin — некорректный логин пользователя.
	ErrInvalidLogin = errors.New("invalid login")

	// ErrInvalidPassword — некорректный пароль пользователя.
	ErrInvalidPassword = errors.New("invalid password")

	// ErrUserAlreadyExists — пользователь уже существует.
	ErrUserAlreadyExists = errors.New("user already exists")

	// ErrSessionNotFound означает, что активная сессия не найдена.
	ErrSessionNotFound = errors.New("session not found")

	// ErrUserNotFound означает, что пользователь не найден.
	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidCredentials означает, что логин или пароль неверны.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInvalidRefreshToken означает, что токен обновления недействителен.
	ErrInvalidRefreshToken = errors.New("invalid refresh token")

	// ErrInvalidAccessToken означает, что токен доступа недействителен.
	ErrInvalidAccessToken = errors.New("invalid access token")
)
