package entities

import "errors"

var (
	// ErrInvalidLogin некорректный логин пользователя.
	ErrInvalidLogin = errors.New("invalid login")

	// ErrInvalidPassword некорректный пароль пользователя.
	ErrInvalidPassword = errors.New("invalid password")

	// ErrUserAlreadyExists пользователь уже существует.
	ErrUserAlreadyExists = errors.New("user already exists")

	// ErrSessionNotFound активная сессия не найдена.
	ErrSessionNotFound = errors.New("session not found")

	// ErrUserNotFound пользователь не найден.
	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidCredentials логин или пароль неверны.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInvalidRefreshToken токен обновления недействителен.
	ErrInvalidRefreshToken = errors.New("invalid refresh token")

	// ErrInvalidAccessToken токен доступа недействителен.
	ErrInvalidAccessToken = errors.New("invalid access token")

	// ErrVaultAlreadyExists хранилище пользователя уже существует.
	ErrVaultAlreadyExists = errors.New("vault already exists")

	// ErrInvalidEncryptedKey некорректный зашифрованный ключ хранилища.
	ErrInvalidEncryptedKey = errors.New("invalid encrypted vault key")

	// ErrInvalidVaultSalt некорректная соль хранилища.
	ErrInvalidVaultSalt = errors.New("invalid vault salt")

	// ErrVaultNotFound хранилище пользователя не найдено.
	ErrVaultNotFound = errors.New("vault not found")

	// ErrInvalidUserDataType тип данных некорректен.
	ErrInvalidUserDataType = errors.New("invalid user data type")

	// ErrInvalidEncryptedData зашифрованные данные некорректны.
	ErrInvalidEncryptedData = errors.New("invalid encrypted data")

	// ErrInvalidNonce nonce имеет некорректный размер.
	ErrInvalidNonce = errors.New("invalid nonce")

	// ErrUserDataTooLarge превышен допустимый размер данных.
	ErrUserDataTooLarge = errors.New("user data too large")

	// ErrUserDataNotFound запись данных не найдена.
	ErrUserDataNotFound = errors.New("user data not found")

	// ErrInvalidUserDataID идентификатор записи некорректен.
	ErrInvalidUserDataID = errors.New("invalid user data id")

	// ErrInvalidBinaryData бинарные данные некорректны.
	ErrInvalidBinaryData = errors.New("invalid binary data")

	// ErrInvalidUserDataVersion некорректная версия записи.
	ErrInvalidUserDataVersion = errors.New("invalid user data version")

	// ErrUserDataVersionConflict запись была изменена после её получения клиентом.
	ErrUserDataVersionConflict = errors.New("user data version conflict")
)
