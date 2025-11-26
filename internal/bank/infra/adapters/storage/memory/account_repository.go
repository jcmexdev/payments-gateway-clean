package memory

import (
	"context"
	"errors"
	"fmt"

	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/entity"
	"github.com/jcmexdev/payment-gateway-clean/internal/bank/domain/port"
)

type accountRepository struct {
	accounts map[string]*entity.Account
}

func NewAccountRepository() port.AccountRepository {
	return &accountRepository{
		accounts: map[string]*entity.Account{
			"123": {
				ID:      "123",
				Balance: float64(123),
			},
		},
	}
}

func (repo accountRepository) FindByID(ctx context.Context, id string) (*entity.Account, error) {
	account, exist := repo.accounts[id]
	if !exist {
		return &entity.Account{}, errors.New(fmt.Sprintf("not found %s", id))
	}

	return account, nil
}
