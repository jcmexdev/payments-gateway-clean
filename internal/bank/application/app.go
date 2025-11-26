package application

import (
	"net/http"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/infra/adapters/storage/memory"
	httpx "github.com/jcmexdev/payment-gateway-clean/internal/bank/infra/http"
	"github.com/jcmexdev/payment-gateway-clean/internal/bank/infra/http/handlers"
	"github.com/jcmexdev/payment-gateway-clean/internal/bank/usecase"
)

type App struct {
}

func New() *App {
	return &App{}
}

func (app *App) Run() {
	accountRepository := memory.NewAccountRepository()
	balanceUseCase := usecase.NewGetBalanceUseCase(accountRepository)
	balanceHandler := handlers.NewGetBalanceHandler(balanceUseCase)

	h := httpx.BankHandlers{
		GetBalanceHandler: balanceHandler,
	}

	r := httpx.NewRouter(h)
	if err := http.ListenAndServe("localhost:8080", r); err != nil {
		panic(err)
	}
}
