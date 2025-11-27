package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

type successResponse struct {
	RequestId string `json:"request_id"`
	Data      any    `json:"data"`
}

type errorResponse struct {
	RequestId string `json:"request_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}

type Handler interface {
	Handle(w http.ResponseWriter, r *http.Request) error
}

func WriteSuccess(w http.ResponseWriter, r *http.Request, status int, data any) error {
	reqId := middleware.GetReqID(r.Context())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := successResponse{
		RequestId: reqId,
		Data:      data,
	}

	return json.NewEncoder(w).Encode(resp)
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	reqId := middleware.GetReqID(r.Context())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := errorResponse{
		RequestId: reqId,
		Code:      code,
		Message:   message,
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func WrapHandler(h Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h.Handle(w, r); err != nil {
			WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", "Ocurrió un error en la solicitud.")
		}
	}
}
