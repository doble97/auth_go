package container

import (
	"net/http"

	authusecase "github.com/doble97/auth_go/internal/auth/application/use_case"
	"github.com/doble97/auth_go/internal/auth/infrastructure/datasources"
	"github.com/doble97/auth_go/internal/auth/infrastructure/http/handlers"
	"github.com/doble97/auth_go/internal/auth/infrastructure/repositories"
	sharedmiddleware "github.com/doble97/auth_go/internal/shared/infrastructure/http/middleware"
	"github.com/doble97/auth_go/internal/shared/platform/database"
)

type Container struct {
	LoginHandler    *handlers.LoginHandler
	RegisterHandler *handlers.RegisterHandler
	Router          *http.ServeMux
}

func NewContainer() *Container {
	conn := database.NewDatabase()
	ds := datasources.NewAuthDS(conn)
	repo := repositories.NewAuthRepo(ds)
	loginHandler := handlers.NewLoginHandler(authusecase.NewLoginUseCase(repo))
	registerHandler := handlers.NewRegisterHandler(authusecase.NewRegisterUseCase(repo))
	// rutas
	router := http.NewServeMux()
	apiV1 := http.NewServeMux()
	apiV1.Handle("POST /login", sharedmiddleware.ResponseMiddleware(loginHandler.Handle))
	apiV1.Handle("POST /register", sharedmiddleware.ResponseMiddleware(registerHandler.Handle))
	router.Handle("/api/v1/auth/", http.StripPrefix("/api/v1/auth", apiV1))
	return &Container{
		LoginHandler:    loginHandler,
		RegisterHandler: registerHandler,
		Router:          router,
	}
	// repo
	// loginHandlers := handlers.NewLoginHandler(uc sharedinterfaces.UseCase[authusecase.LoginInput, authusecase.LoginOutput])
}
