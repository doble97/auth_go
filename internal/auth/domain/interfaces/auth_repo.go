package interfaces

import "github.com/doble97/auth_go/internal/auth/domain/entities"

type AuthRepo interface {
	RegisterUser(data *entities.User) (*entities.User, error)
	LoginUser(data *entities.User) (*entities.User, error)
}
