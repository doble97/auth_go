package authusecase

import (
	"context"

	"github.com/doble97/auth_go/internal/auth/domain/entities"
	"github.com/doble97/auth_go/internal/auth/domain/interfaces"
	sharedinterfaces "github.com/doble97/auth_go/internal/shared/domain/interfaces"
)

type LoginInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginOutput struct {
	Token string
}
type LoginUseCase struct {
	repo interfaces.AuthRepo
}

func NewLoginUseCase(repo interfaces.AuthRepo) sharedinterfaces.UseCase[LoginInput, *LoginOutput] {
	return &LoginUseCase{repo: repo}
}

func (uc *LoginUseCase) Execute(ctx context.Context, data LoginInput) (*LoginOutput, error) {
	newUser := &entities.User{Email: data.Email, Password: data.Password}
	result, err := uc.repo.LoginUser(newUser)
	if err != nil {
		return nil, err
	}
	return &LoginOutput{result.Password}, nil
}
