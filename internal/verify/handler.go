package verify

import (
	"net/http"
	"server/email/configs"
)

type VerifyHandler struct {
	*configs.Config
}

func NewVerifyHandler(router *http.ServeMux, config configs.Config) {
	handler := VerifyHandler{
		Config: &config,
	}
	router.HandleFunc("POST /send", handler.send())
	router.HandleFunc("GET /verify/{hash}", handler.verify())
}

func (handler *VerifyHandler) send() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {

	}
}

func (handler *VerifyHandler) verify() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {

	}
}
