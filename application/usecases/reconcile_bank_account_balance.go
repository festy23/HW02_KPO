package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type ReconcileBankAccountBalanceCommand struct {
	Facade *facades.ReconciliationFacade
	ID     uuid.UUID
}

func (c *ReconcileBankAccountBalanceCommand) Name() string {
	return "ReconcileBankAccountBalance"
}

func (c *ReconcileBankAccountBalanceCommand) Execute(ctx context.Context) error {
	return c.Facade.ReconcileBankAccountBalance(ctx, c.ID)
}
