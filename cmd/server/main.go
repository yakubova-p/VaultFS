package main

import (
	"log"
	"net/http"

	"vaultfs/internal/config"
	"vaultfs/internal/db"
	"vaultfs/internal/handler"
	"vaultfs/internal/repository"
	"vaultfs/internal/service"
	"vaultfs/internal/session"
	"vaultfs/internal/storage"
)

func main() {
	cfg := config.Load()

	sqlDB, err := db.Connect(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	disk, err := storage.NewDisk(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepo(sqlDB)
	fileRepo := repository.NewFileRepo(sqlDB)
	sessions := session.NewStore()

	authSvc := service.NewAuthService(userRepo, sessions)
	fileSvc := service.NewFileService(fileRepo, disk)

	router := handler.NewRouter(authSvc, fileSvc)

	log.Println("listening on", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, router))
}
