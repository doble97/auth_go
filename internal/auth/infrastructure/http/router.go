package infrahttp

import (
	"net/http"

	"github.com/doble97/auth_go/internal/auth/infrastructure/http/handlers"
)

func GetLoginRouting(mux *http.ServeMux, handler *handlers.LoginHandler) {
	mux.HandleFunc("POST /login", handler.Handle)
}

func GetRegisterRouting(mux *http.ServeMux, handler *handlers.RegisterHandler) {
	mux.HandleFunc("POST /register", handler.Handle)
}
