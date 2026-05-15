package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const uploadsDir = "uploads"

type localStorage struct{}

func newLocalStorage() Storage {
	return &localStorage{}
}

func (l *localStorage) Upload(_ context.Context, key string, r io.Reader, _ string) (string, error) {
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return "", fmt.Errorf("create uploads dir: %w", err)
	}

	dst := filepath.Join(uploadsDir, key)
	f, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, r); err != nil {
		os.Remove(dst)
		return "", fmt.Errorf("write file: %w", err)
	}

	return "/" + uploadsDir + "/" + key, nil
}
