package main

import (
	"fmt"
	"net/http"
	"server/email/configs"
	"server/email/internal/verify"
)

func main() {
	myConfig := configs.LoadConfig()
	router := http.NewServeMux()
	verify.NewVerifyHandler(router, *myConfig)
	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}
	fmt.Println("Server starting on port :8081")
	server.ListenAndServe()
}
