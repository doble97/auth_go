package repositories

import (
	"github.com/doble97/auth_go/internal/auth/domain/entities"
	"github.com/doble97/auth_go/internal/auth/domain/interfaces"
	sharedentities "github.com/doble97/auth_go/internal/shared/domain/entities"
)

type AuthRepoImp struct {
	interfaces.AuthDS
}

// LoginUser implements [interfaces.AuthRepo].
func (ds *AuthRepoImp) LoginUser(data *entities.User) (*entities.User, error) {
	result, err := ds.GetUserByEmail(data.Email)
	if err != nil {
		return nil, err
	}
	if data.Password == result.Password {
		return result, nil
	}
	return nil, sharedentities.ErrInvalidCredentials
}

// RegisterUser implements [interfaces.AuthRepo].
func (a *AuthRepoImp) RegisterUser(data *entities.User) (*entities.User, error) {
	_, err := a.GetUserByEmail(data.Email)
	if err == nil {
		return nil, sharedentities.ErrCreateUser
	}
	return a.InsertUser(data)
}

func NewAuthRepo(ds interfaces.AuthDS) interfaces.AuthRepo {
	return &AuthRepoImp{AuthDS: ds}
}
