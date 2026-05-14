package interfaces

import "github.com/doble97/auth_go/internal/auth/domain/entities"

type AuthDS interface {
	GetUserByEmail(email string) (*entities.User, error)
	InsertUser(data *entities.User) (*entities.User, error)
}
