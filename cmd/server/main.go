package main

import (
	"context"
	"fmt"
	"log"

	"github.com/wungjyan/mblog/server/config"
	"github.com/wungjyan/mblog/server/db"
	"github.com/wungjyan/mblog/server/repo"
	"github.com/wungjyan/mblog/server/router"
	"github.com/wungjyan/mblog/server/storage"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := config.Load(); err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := db.Init(config.C.DatabaseURL); err != nil {
		log.Fatalf("init db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(context.Background()); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	seedAdmin()

	store, err := storage.New(config.C)
	if err != nil {
		log.Fatalf("init storage: %v", err)
	}

	r := router.Setup(router.Options{
		Pool:           db.Pool,
		Storage:        store,
		MaxUploadBytes: config.C.UploadMaxSizeMB << 20,
	})

	addr := fmt.Sprintf(":%s", config.C.Port)
	log.Printf("mblog starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func seedAdmin() {
	hash, err := bcrypt.GenerateFromPassword([]byte(config.C.AdminPass), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("hash admin password: %v", err)
	}

	userRepo := repo.NewUserRepo(db.Pool)
	if err := userRepo.CreateIfNotExists(context.Background(), config.C.AdminUser, string(hash), "admin"); err != nil {
		log.Fatalf("seed admin: %v", err)
	}

	log.Printf("admin user '%s' ready", config.C.AdminUser)
}
