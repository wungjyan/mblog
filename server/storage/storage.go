package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/wungjyan/mblog/server/config"
)

type Storage interface {
	Upload(ctx context.Context, key string, r io.Reader, contentType string) (string, error)
}

func New(cfg *config.Config) (Storage, error) {
	switch cfg.StorageType {
	case "s3":
		return newS3Storage(cfg)
	case "local", "":
		return newLocalStorage(), nil
	default:
		return nil, fmt.Errorf("unknown storage type: %s", cfg.StorageType)
	}
}
