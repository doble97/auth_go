package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	authusecase "github.com/doble97/auth_go/internal/auth/application/use_case"
	sharedinterfaces "github.com/doble97/auth_go/internal/shared/domain/interfaces"
)

type RegisterHandler struct {
	uc sharedinterfaces.UseCase[authusecase.RegisterInput, *authusecase.RegisterOutput]
}

func NewRegisterHandler(uc sharedinterfaces.UseCase[authusecase.RegisterInput, *authusecase.RegisterOutput]) *RegisterHandler {
	return &RegisterHandler{uc: uc}
}

func (h *RegisterHandler) Handle(w http.ResponseWriter, r *http.Request) (*authusecase.RegisterOutput, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)
	var result authusecase.RegisterInput
	// 2. Leer todo a un slice de bytes
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if err := validate.Struct(result); err != nil {
		return nil, err
	}
	// fmt.Fprint(w, "HOLA MUNDO")
	data, err := h.uc.Execute(r.Context(), result)
	if err != nil {
		return nil, err
	}
	return data, nil
}
