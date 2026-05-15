package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	authusecase "github.com/doble97/auth_go/internal/auth/application/use_case"
	sharedentities "github.com/doble97/auth_go/internal/shared/domain/entities"
	sharedinterfaces "github.com/doble97/auth_go/internal/shared/domain/interfaces"
	"github.com/go-playground/validator/v10"
)

type LoginHandler struct {
	uc sharedinterfaces.UseCase[authusecase.LoginInput, *authusecase.LoginOutput]
}

func NewLoginHandler(uc sharedinterfaces.UseCase[authusecase.LoginInput, *authusecase.LoginOutput]) *LoginHandler {
	return &LoginHandler{uc}
}

var validate = validator.New()

func (h *LoginHandler) Handle(w http.ResponseWriter, r *http.Request) (*authusecase.LoginOutput, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)
	var result authusecase.LoginInput
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, sharedentities.ErrInvalidContent
	}
	if err := validate.Struct(result); err != nil {
		return nil, sharedentities.ErrInvalidContent
	}
	data, err := h.uc.Execute(r.Context(), result)
	if err != nil {
		return nil, err
	}
	return data, nil
}
