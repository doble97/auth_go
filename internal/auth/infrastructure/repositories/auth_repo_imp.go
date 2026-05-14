package repositories

import (
	"fmt"

	"github.com/doble97/auth_go/internal/auth/domain/entities"
	"github.com/doble97/auth_go/internal/auth/domain/interfaces"
)

type AuthRepoImp struct {
	interfaces.AuthDS
}

// LoginUser implements [interfaces.AuthRepo].
func (ds *AuthRepoImp) LoginUser(data *entities.User) (*entities.User, error) {
	data, err := ds.GetUserByEmail(data.Email)
	if err != nil {
		return nil, fmt.Errorf("Error no logueado %v", err)
	}
	return data, nil
}

// RegisterUser implements [interfaces.AuthRepo].
func (a *AuthRepoImp) RegisterUser(data *entities.User) (*entities.User, error) {
	_, err := a.GetUserByEmail(data.Email)
	if err == nil {
		return nil, fmt.Errorf("Usuario existente")
	}
	return a.InsertUser(data)
}

func NewAuthRepo(ds interfaces.AuthDS) interfaces.AuthRepo {
	return &AuthRepoImp{AuthDS: ds}
}
