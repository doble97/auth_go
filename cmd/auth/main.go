package main

import (
	"log"
	"net/http"

	infrahttp "github.com/doble97/auth_go/internal/auth/infrastructure/http"
	"github.com/doble97/auth_go/internal/shared/infrastructure/container"
	sharedmiddleware "github.com/doble97/auth_go/internal/shared/infrastructure/http/middleware"
	sharedlogger "github.com/doble97/auth_go/internal/shared/platform/logger"
)

func main() {
	containers := container.NewContainer()
	router := http.NewServeMux()
	l := sharedlogger.New()
	logMidleware := sharedmiddleware.LoggerMiddleware(l)
	apiV1 := http.NewServeMux()
	infrahttp.GetLoginRouting(apiV1, containers.LoginHandler)
	infrahttp.GetRegisterRouting(apiV1, containers.RegisterHandler)
	router.Handle("/api/v1/auth/", http.StripPrefix("/api/v1/auth", apiV1))
	handlersWithLoggin := logMidleware(router)
	log.Printf("Server running on port 8080")
	http.ListenAndServe(":8080", handlersWithLoggin)
}
