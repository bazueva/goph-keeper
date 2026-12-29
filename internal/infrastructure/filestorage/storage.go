package filestorage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type storage struct {
	directory string
}

// NewStorage создаёт файловое хранилище.
func NewStorage(directory string) (*storage, error) {
	if directory == "" {
		return nil, errors.New("storage directory is required")
	}

	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}

	return &storage{
		directory: directory,
	}, nil
}

// Save сохраняет бинарные данные в директории пользователя
func (s *storage) Save(userID int64, data []byte) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user id")
	}

	directory := s.userDirectory(userID)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return "", fmt.Errorf("create user directory: %w", err)
	}

	file, err := os.CreateTemp(directory, "*.bin")
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(file.Name())

		return "", fmt.Errorf("write file: %w", err)
	}

	if err := file.Close(); err != nil {
		_ = os.Remove(file.Name())

		return "", fmt.Errorf("close file: %w", err)
	}

	return filepath.Base(file.Name()), nil
}

// Delete удаляет файл из директории пользователя.
func (s *storage) Delete(userID int64, fileName string) error {
	if userID <= 0 {
		return errors.New("invalid user id")
	}

	if err := validateFileName(fileName); err != nil {
		return err
	}

	directory, err := os.OpenRoot(s.userDirectory(userID))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open user directory: %w", err)
	}
	defer directory.Close()

	err = directory.Remove(fileName)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete file: %w", err)
	}

	return nil
}

// Read возвращает содержимое файла из директории пользователя.
func (s *storage) Read(userID int64, fileName string) ([]byte, error) {
	if userID <= 0 {
		return nil, errors.New("invalid user id")
	}

	if err := validateFileName(fileName); err != nil {
		return nil, err
	}

	directory, err := os.OpenRoot(s.userDirectory(userID))
	if err != nil {
		return nil, fmt.Errorf("open user directory: %w", err)
	}
	defer directory.Close()

	data, err := directory.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	return data, nil
}

func (s *storage) userDirectory(userID int64) string {
	return filepath.Join(
		s.directory,
		strconv.FormatInt(userID, 10),
	)
}

func validateFileName(fileName string) error {
	if !filepath.IsLocal(fileName) ||
		filepath.Base(fileName) != fileName ||
		filepath.Ext(fileName) != ".bin" {
		return errors.New("invalid file name")
	}

	return nil
}
