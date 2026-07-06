package main

import (
	"fmt"
	"learn/configs"
	"learn/internal/auth"
	"learn/pkg/db"
	"net/http"
)

func main() {
	conf := configs.LoadConf()
	_ = db.NewDb(conf)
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
