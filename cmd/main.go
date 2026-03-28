package main

import (
	"fmt"
	"net/http"

	"go-adv/httpserv/internal/random"
)

func main() {
	router := http.NewServeMux()

	random.NewRandomHandler(router)

	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}

	fmt.Println("Server is on port 8081")
	server.ListenAndServe()
}
