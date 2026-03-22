package randomapi

import (
	"fmt"
	"net/http"
)

func RunServer() {
	router := http.NewServeMux()
	NewRandomHandler(router)
	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}
	fmt.Println("Server running on port 8080")
	server.ListenAndServe()
}
