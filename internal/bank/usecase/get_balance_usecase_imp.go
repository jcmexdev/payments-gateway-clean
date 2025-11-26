package usecase

import (
	"context"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/entity"
	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/port"
)

type getBalanceUseCase struct {
	repo port.AccountRepository
}

func NewGetBalanceUseCase(repo port.AccountRepository) port.GetBalanceUseCase {
	return getBalanceUseCase{repo: repo}
}

func (u getBalanceUseCase) Execute(ctx context.Context, id string) (*entity.Account, error) {
	return u.repo.FindByID(ctx, id)
}
