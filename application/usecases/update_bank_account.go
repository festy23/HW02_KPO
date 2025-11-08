package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
)

type UpdateBankAccountCommand struct {
	Facade      *facades.BankAccountFacade
	ID          uuid.UUID
	AccountName string
	Balance     float64
	Result      *entities.BankAccount
}

func (c *UpdateBankAccountCommand) Name() string {
	return "UpdateBankAccount"
}

func (c *UpdateBankAccountCommand) Execute(ctx context.Context) error {
	account, err := c.Facade.UpdateBankAccount(ctx, c.ID, c.AccountName, c.Balance)
	if err != nil {
		return err
	}

	c.Result = account
	return nil
}
