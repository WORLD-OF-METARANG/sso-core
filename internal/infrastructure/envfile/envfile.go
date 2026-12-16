// Package envfile loads local configuration without replacing deployment/CI
// variables. Secrets are never included in configuration error messages.
package envfile

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func Load() error {
	path := os.Getenv("ENV_FILE")
	explicit := path != ""
	if !explicit {
		path = ".env"
	}
	// ENV_FILE is selected by the deployment operator. Let the loader open it
	// directly so there is no separate filesystem check before the read.
	err := godotenv.Load(path)
	if errors.Is(err, os.ErrNotExist) && !explicit {
		return nil
	}
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return errors.New("environment file is not accessible")
	}
	if err != nil {
		return errors.New("invalid environment file")
	}
	return nil
}

func MustLoad() {
	if err := Load(); err != nil {
		log.Fatal(err)
	}
}
