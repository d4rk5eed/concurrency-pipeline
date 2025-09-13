package random

import (
	"math/rand/v2"
	"net/http"
	"strconv"
)

type RandomHandler struct{}

func NewRandomHandler(router *http.ServeMux) {
	handler := &RandomHandler{}
	router.HandleFunc("/rand", handler.Random())
}

func (h *RandomHandler) Random() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := strconv.Itoa(rand.IntN(6) + 1)
		w.Write([]byte(c))
	}
}
