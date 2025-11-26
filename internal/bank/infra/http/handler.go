package http

import (
	"net/http"
)

type Handler interface {
	Handle(w http.ResponseWriter, r *http.Request) error
}

func WrapHandler(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h.Handle(w, r); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
	}
}
