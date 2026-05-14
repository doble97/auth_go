package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	authusecase "github.com/doble97/auth_go/internal/auth/application/use_case"
	sharedinterfaces "github.com/doble97/auth_go/internal/shared/domain/interfaces"
	sharedresponses "github.com/doble97/auth_go/internal/shared/infrastructure/http/responses"
	"github.com/go-playground/validator/v10"
)

type LoginHandler struct {
	uc sharedinterfaces.UseCase[authusecase.LoginInput, *authusecase.LoginOutput]
}

func NewLoginHandler(uc sharedinterfaces.UseCase[authusecase.LoginInput, *authusecase.LoginOutput]) *LoginHandler {
	return &LoginHandler{uc}
}

var validate = validator.New()

func (h *LoginHandler) Handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)
	var result authusecase.LoginInput
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &result); err != nil {
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(sharedresponses.NewErrorResponse(err.Error()))
		return
	}
	if err := validate.Struct(result); err != nil {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(sharedresponses.NewErrorResponse(err.Error()))
		return
	}
	data, err := h.uc.Execute(r.Context(), result)
	if err != nil {
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(sharedresponses.NewErrorResponse(err.Error()))
		return
	}
	w.WriteHeader(200)
	err = json.NewEncoder(w).Encode(sharedresponses.NewSuccessResponse(data))
	if err != nil {
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(sharedresponses.NewErrorResponse(err.Error()))
	}
}
