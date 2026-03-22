package randomapi

import (
	"fmt"
	"math/rand/v2"
	"net/http"
)

type RandomHandlerApi struct{}

func NewRandomHandler(router *http.ServeMux) {
	handler := &RandomHandlerApi{}
	router.HandleFunc("/random", handler.GetRandom())
}
func (handler *RandomHandlerApi) GetRandom() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		dice := rand.IntN(6) + 1
		fmt.Fprintf(w, "%d", dice)
	}
}
