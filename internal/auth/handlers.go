package auth

import (
	"fmt"
	"learn/configs"
	"learn/pkg/request"
	"learn/pkg/response"
	"net/http"
)

type AuthHandler struct {
	*configs.Conf
}

type AuthHandlerDeps struct {
	*configs.Conf
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{Conf: deps.Conf}
	router.HandleFunc("POST /auth/login", handler.AuthLoginRoute())
	router.HandleFunc("POST /auth/reg", handler.AuthRegRoute())
}

func (th *AuthHandler) AuthLoginRoute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := request.HandleBody[LoginRequest](w, r)
		if err != nil {
			return
		}
		fmt.Println(body)
		res := LoginResp{Token: th.Conf.Auth.Secret}
		response.Json(w, res, http.StatusOK)
	}
}

func (th *AuthHandler) AuthRegRoute() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := request.HandleBody[RegRequest](w, r)
		if err != nil {
			return
		}
		fmt.Println(body)
		res := LoginResp{Token: th.Conf.Auth.Secret}
		response.Json(w, res, http.StatusCreated)
	}
}
