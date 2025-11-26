package port

import (
	"context"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/entity"
)

type AccountRepository interface {
	FindByID(ctx context.Context, id string) (*entity.Account, error)
}
