package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type CreateBankAccountCommand struct {
	Facade      *facades.BankAccountFacade
	ID          uuid.UUID
	AccountName string
	Balance     float64
	Result      *facades.BankAccount
}

func (c *CreateBankAccountCommand) Name() string {
	return "CreateBankAccount"
}

func (c *CreateBankAccountCommand) Execute(ctx context.Context) error {
	account, err := c.Facade.CreateBankAccount(ctx, c.ID, c.AccountName, c.Balance)
	if err != nil {
		return err
	}

	c.Result = account
	return nil
}
