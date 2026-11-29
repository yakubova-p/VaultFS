package handler

import (
	"net/http"

	"vaultfs/internal/service"
)

func NewRouter(authSvc *service.AuthService, fileSvc *service.FileService) http.Handler {
	authH := NewAuthHandler(authSvc)
	fileH := NewFileHandler(fileSvc)
	requireAuth := Auth(authSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", authH.Register)
	mux.HandleFunc("POST /login", authH.Login)
	mux.HandleFunc("POST /files", requireAuth(fileH.Upload))
	mux.HandleFunc("GET /files", requireAuth(fileH.List))
	mux.HandleFunc("GET /files/{id}", requireAuth(fileH.Download))
	mux.HandleFunc("DELETE /files/{id}", requireAuth(fileH.Delete))
	return mux
}
