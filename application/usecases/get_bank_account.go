package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	"hw02_kpo/domain/entities"
)

type GetBankAccountCommand struct {
	Facade *facades.BankAccountFacade
	ID     uuid.UUID
	Result *entities.BankAccount
}

func (c *GetBankAccountCommand) Name() string {
	return "GetBankAccount"
}

func (c *GetBankAccountCommand) Execute(ctx context.Context) error {
	account, err := c.Facade.GetBankAccount(ctx, c.ID)
	if err != nil {
		return err
	}

	c.Result = account
	return nil
}
