package container

import (
	authusecase "github.com/doble97/auth_go/internal/auth/application/use_case"
	"github.com/doble97/auth_go/internal/auth/infrastructure/datasources"
	"github.com/doble97/auth_go/internal/auth/infrastructure/http/handlers"
	"github.com/doble97/auth_go/internal/auth/infrastructure/repositories"
	"github.com/doble97/auth_go/internal/shared/platform/database"
)

type Container struct {
	LoginHandler    *handlers.LoginHandler
	RegisterHandler *handlers.RegisterHandler
}

func NewContainer() *Container {
	conn := database.NewDatabase()
	ds := datasources.NewAuthDS(conn)
	repo := repositories.NewAuthRepo(ds)
	loginHandler := handlers.NewLoginHandler(authusecase.NewLoginUseCase(repo))
	registerHandler := handlers.NewRegisterHandler(authusecase.NewRegisterUseCase(repo))
	return &Container{
		LoginHandler:    loginHandler,
		RegisterHandler: registerHandler,
	}
	// repo
	// loginHandlers := handlers.NewLoginHandler(uc sharedinterfaces.UseCase[authusecase.LoginInput, authusecase.LoginOutput])
}
