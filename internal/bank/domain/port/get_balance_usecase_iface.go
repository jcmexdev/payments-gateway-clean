package port

import (
	"context"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/entity"
)

type GetBalanceUseCase interface {
	Execute(ctx context.Context, id string) (*entity.Account, error)
}
