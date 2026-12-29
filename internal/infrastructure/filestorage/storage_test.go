package filestorage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewStorage(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		directory := filepath.Join(t.TempDir(), "files")

		storage, err := NewStorage(directory)

		require.NoError(t, err)
		require.NotNil(t, storage)
		require.Equal(t, directory, storage.directory)
		require.DirExists(t, directory)
	})

	t.Run("empty directory", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage("")

		require.EqualError(t, err, "storage directory is required")
		require.Nil(t, storage)
	})

	t.Run("create directory error", func(t *testing.T) {
		t.Parallel()

		filePath := filepath.Join(t.TempDir(), "file")

		err := os.WriteFile(filePath, []byte("test"), 0600)
		require.NoError(t, err)

		storage, err := NewStorage(filePath)

		require.ErrorContains(t, err, "create storage directory:")
		require.Nil(t, storage)
	})
}

func TestSave(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	data := []byte("encrypted-binary-data")

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		fileName, err := storage.Save(userID, data)

		require.NoError(t, err)
		require.NotEmpty(t, fileName)
		require.Equal(t, ".bin", filepath.Ext(fileName))
		require.Equal(t, filepath.Base(fileName), fileName)

		userDirectory := filepath.Join(directory, "1")
		filePath := filepath.Join(userDirectory, fileName)

		require.DirExists(t, userDirectory)
		require.FileExists(t, filePath)

		result, err := os.ReadFile(filePath)

		require.NoError(t, err)
		require.Equal(t, data, result)
	})

	t.Run("unique file names", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		firstFileName, err := storage.Save(userID, data)
		require.NoError(t, err)

		secondFileName, err := storage.Save(userID, data)
		require.NoError(t, err)

		require.NotEqual(t, firstFileName, secondFileName)

		userDirectory := filepath.Join(directory, "1")

		require.FileExists(t, filepath.Join(userDirectory, firstFileName))
		require.FileExists(t, filepath.Join(userDirectory, secondFileName))
	})

	t.Run("different users", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		firstFileName, err := storage.Save(1, data)
		require.NoError(t, err)

		secondFileName, err := storage.Save(2, data)
		require.NoError(t, err)

		require.FileExists(
			t,
			filepath.Join(directory, "1", firstFileName),
		)

		require.FileExists(
			t,
			filepath.Join(directory, "2", secondFileName),
		)
	})

	t.Run("invalid user id", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		fileName, err := storage.Save(0, data)

		require.EqualError(t, err, "invalid user id")
		require.Empty(t, fileName)
	})

	t.Run("create user directory error", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		filePath := filepath.Join(directory, "1")

		require.NoError(t, os.WriteFile(
			filePath,
			[]byte("test"),
			0600,
		))

		fileName, err := storage.Save(userID, data)

		require.ErrorContains(t, err, "create user directory:")
		require.Empty(t, fileName)
	})
}

func TestDelete(t *testing.T) {
	t.Parallel()

	userID := int64(1)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		fileName, err := storage.Save(
			userID,
			[]byte("encrypted-data"),
		)
		require.NoError(t, err)

		filePath := filepath.Join(directory, "1", fileName)

		require.FileExists(t, filePath)

		err = storage.Delete(userID, fileName)

		require.NoError(t, err)
		require.NoFileExists(t, filePath)
	})

	t.Run("file not found", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		err = storage.Delete(userID, "not-found.bin")

		require.NoError(t, err)
	})

	t.Run("different users", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		fileName, err := storage.Save(
			1,
			[]byte("encrypted-data"),
		)
		require.NoError(t, err)

		filePath := filepath.Join(directory, "1", fileName)

		err = storage.Delete(2, fileName)

		require.NoError(t, err)
		require.FileExists(t, filePath)
	})

	t.Run("invalid user id", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		err = storage.Delete(0, "file.bin")

		require.EqualError(t, err, "invalid user id")
	})

	t.Run("invalid file name", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storageDirectory := filepath.Join(directory, "storage")

		storage, err := NewStorage(storageDirectory)
		require.NoError(t, err)

		outsideFile := filepath.Join(directory, "outside.bin")

		require.NoError(t, os.WriteFile(
			outsideFile,
			[]byte("test"),
			0600,
		))

		fileNames := []string{
			"",
			"../outside.bin",
			"subdirectory/file.bin",
			outsideFile,
			"file.txt",
		}

		for _, fileName := range fileNames {
			err := storage.Delete(userID, fileName)

			require.EqualError(t, err, "invalid file name")
		}

		require.FileExists(t, outsideFile)
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		fileName := "directory.bin"
		filePath := filepath.Join(directory, "1", fileName)

		require.NoError(t, os.MkdirAll(filePath, 0700))
		require.NoError(t, os.WriteFile(
			filepath.Join(filePath, "file"),
			[]byte("test"),
			0600,
		))

		err = storage.Delete(userID, fileName)

		require.ErrorContains(t, err, "delete file:")
	})
}

func TestRead(t *testing.T) {
	t.Parallel()

	userID := int64(1)
	data := []byte("encrypted-binary-data")

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		fileName, err := storage.Save(userID, data)
		require.NoError(t, err)

		result, err := storage.Read(userID, fileName)

		require.NoError(t, err)
		require.Equal(t, data, result)
	})

	t.Run("file not found", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		_, err = storage.Save(userID, data)
		require.NoError(t, err)

		result, err := storage.Read(userID, "not-found.bin")

		require.ErrorIs(t, err, os.ErrNotExist)
		require.ErrorContains(t, err, "read file:")
		require.Nil(t, result)
	})

	t.Run("user directory not found", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		result, err := storage.Read(userID, "file.bin")

		require.ErrorIs(t, err, os.ErrNotExist)
		require.ErrorContains(t, err, "open user directory:")
		require.Nil(t, result)
	})

	t.Run("different users", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		fileName, err := storage.Save(1, data)
		require.NoError(t, err)

		_, err = storage.Save(2, data)
		require.NoError(t, err)

		result, err := storage.Read(2, fileName)

		require.ErrorIs(t, err, os.ErrNotExist)
		require.Nil(t, result)
	})

	t.Run("invalid user id", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		result, err := storage.Read(0, "file.bin")

		require.EqualError(t, err, "invalid user id")
		require.Nil(t, result)
	})

	t.Run("invalid file name", func(t *testing.T) {
		t.Parallel()

		storage, err := NewStorage(t.TempDir())
		require.NoError(t, err)

		fileNames := []string{
			"",
			"../file.bin",
			"subdirectory/file.bin",
			"file.txt",
		}

		for _, fileName := range fileNames {
			result, err := storage.Read(userID, fileName)

			require.EqualError(t, err, "invalid file name")
			require.Nil(t, result)
		}
	})

	t.Run("symbolic link outside user directory", func(t *testing.T) {
		t.Parallel()

		directory := t.TempDir()

		storage, err := NewStorage(directory)
		require.NoError(t, err)

		_, err = storage.Save(userID, data)
		require.NoError(t, err)

		outsideFile := filepath.Join(directory, "outside.bin")

		require.NoError(t, os.WriteFile(
			outsideFile,
			data,
			0600,
		))

		linkPath := filepath.Join(directory, "1", "link.bin")

		if err := os.Symlink(outsideFile, linkPath); err != nil {
			t.Skipf("symbolic links unavailable: %v", err)
		}

		result, err := storage.Read(userID, "link.bin")

		require.Error(t, err)
		require.Nil(t, result)
	})
}
