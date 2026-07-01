package request

import (
	"encoding/json"
	"io"
	"learn/pkg/response"
	"net/http"

	"github.com/go-playground/validator/v10"
)

func HandleBody[T any](w http.ResponseWriter, r *http.Request) (*T, error) {
	body, err := Decode[T](r.Body)
	if err != nil {
		response.Json(w, err.Error(), http.StatusBadRequest)
		return nil, err
	}
	err = Validate(body)
	if err != nil {
		response.Json(w, err.Error(), http.StatusBadRequest)
		return nil, err
	}
	return &body, nil
}

func Decode[T any](body io.ReadCloser) (T, error) {
	var payload T
	err := json.NewDecoder(body).Decode(&payload)
	if err != nil {
		return payload, err
	}
	return payload, nil
}

func Validate[T any](payload T) error {
	validate := validator.New()
	err := validate.Struct(payload)
	return err
}
