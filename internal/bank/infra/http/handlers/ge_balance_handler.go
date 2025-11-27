package handlers

import (
	"net/http"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/port"
	httpx "github.com/jcmexdev/payment-gateway-clean/internal/bank/infra/http"
)

var _ httpx.Handler = (*getBalanceHandler)(nil)

type getBalanceResponse struct {
	ID      string  `json:"id"`
	Balance float64 `json:"balance"`
}

type getBalanceHandler struct {
	usecase port.GetBalanceUseCase
}

func NewGetBalanceHandler(usecase port.GetBalanceUseCase) httpx.Handler {
	return getBalanceHandler{usecase: usecase}
}

func (h getBalanceHandler) Handle(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")

	acc, err := h.usecase.Execute(r.Context(), id)
	if err != nil {
		return err
	}
	resp := getBalanceResponse{
		ID:      acc.ID,
		Balance: acc.Balance,
	}

	return httpx.WriteSuccess(w, r, http.StatusOK, resp)
}
