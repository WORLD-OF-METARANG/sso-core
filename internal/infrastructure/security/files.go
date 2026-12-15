package security

import (
	"errors"
	"os"
	"path/filepath"
)

func readPrivateFile(path string) ([]byte, error) {
	parent := filepath.Dir(filepath.Clean(path))
	name := filepath.Base(path)
	root, err := os.OpenRoot(parent)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(name)
}

func createPrivateFile(path string, data []byte) error {
	parent := filepath.Dir(filepath.Clean(path))
	name := filepath.Base(path)
	root, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer root.Close()
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return os.ErrExist
	}
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
