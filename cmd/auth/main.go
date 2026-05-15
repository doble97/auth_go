package main

import (
	"log"
	"net/http"

	"github.com/doble97/auth_go/internal/shared/infrastructure/container"
	sharedmiddleware "github.com/doble97/auth_go/internal/shared/infrastructure/http/middleware"
	sharedlogger "github.com/doble97/auth_go/internal/shared/platform/logger"
)

func main() {
	containers := container.NewContainer()
	l := sharedlogger.New()
	logMidleware := sharedmiddleware.LoggerMiddleware(l)
	handlersWithLoggin := logMidleware(containers.Router)
	log.Printf("Server running on port 8080")
	err := http.ListenAndServe(":8080", handlersWithLoggin)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
