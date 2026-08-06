package utils

import (
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"stackbridge/internal/constants"
)

func FindProjectRoot(ctx context.Context) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)

		if parent == dir {
			return "", errors.New("project root (go.mod) not found")
		}
		dir = parent
	}
}

func ReadPathArg() string {
	var path string
	flag.StringVar(&path, "c", "", "config path")
	flag.Parse()
	return path
}

func ReadEnvArg(arg string) string {
	env := os.Getenv(arg)
	return env
}

func ReadPathEnv() string {
	return ReadEnvArg(constants.ConfigPath)
}
