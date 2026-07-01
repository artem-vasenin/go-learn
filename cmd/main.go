package main

import (
	"fmt"
	"learn/configs"
	"learn/internal/auth"
	"net/http"
)

func main() {
	conf := configs.LoadConf()
	router := http.NewServeMux()
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{Conf: conf})

	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	fmt.Println("Server started on http://localhost:8080")
	err := server.ListenAndServe()
	if err != nil {
		return
	}
}
