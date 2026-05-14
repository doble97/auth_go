package authusecase

import (
	"context"

	"github.com/doble97/auth_go/internal/auth/domain/entities"
	"github.com/doble97/auth_go/internal/auth/domain/interfaces"
	sharedinterfaces "github.com/doble97/auth_go/internal/shared/domain/interfaces"
)

type RegisterInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required,min=5"`
	LastName string `json:"last_name" validate:"required"`
}

type RegisterOutput struct {
	UserID   int
	Email    string
	Name     string
	LastName string
}

type RegisterUseCase struct {
	repo interfaces.AuthRepo
}

// Execute implements [sharedinterfaces.UseCase].
func (r *RegisterUseCase) Execute(ctx context.Context, data RegisterInput) (*RegisterOutput, error) {
	newUser := &entities.User{Name: data.Name, LastName: data.LastName, Email: data.Email, Password: data.Password}
	result, err := r.repo.RegisterUser(newUser)
	if err != nil {
		return nil, err
	}
	return &RegisterOutput{UserID: *result.ID, Email: result.Email, Name: result.Name, LastName: result.LastName}, nil
}

func NewRegisterUseCase(repo interfaces.AuthRepo) sharedinterfaces.UseCase[RegisterInput, *RegisterOutput] {
	return &RegisterUseCase{repo: repo}
}
