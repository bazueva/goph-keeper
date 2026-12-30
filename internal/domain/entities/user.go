package entities

type RegisterRequest struct {
	Login    string
	Password string
}

type RegisterResponse struct {
	UserID       int64
	AccessToken  string
	RefreshToken string
}

// LoginRequest содержит данные для аутентификации пользователя.
type LoginRequest struct {
	Login    string
	Password string
}

// User содержит данные зарегистрированного пользователя.
type User struct {
	ID           int64
	Login        string
	PasswordHash string
}
