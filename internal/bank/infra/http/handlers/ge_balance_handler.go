package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/port"
	httpx "github.com/jcmexdev/payment-gateway-clean/internal/bank/infra/http"
)

var _ httpx.Handler = (*getBalanceHandler)(nil)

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
	resp := struct {
		ID      string
		Balance float64
	}{
		ID:      acc.ID,
		Balance: acc.Balance,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		return err
	}

	return nil
}
