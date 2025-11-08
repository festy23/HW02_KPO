package usecases

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
)

type DeleteBankAccountCommand struct {
	Facade  *facades.BankAccountFacade
	ID      uuid.UUID
	Deleted bool
}

func (c *DeleteBankAccountCommand) Name() string {
	return "DeleteBankAccount"
}

func (c *DeleteBankAccountCommand) Execute(ctx context.Context) error {
	if err := c.Facade.DeleteBankAccount(ctx, c.ID); err != nil {
		return err
	}

	c.Deleted = true
	return nil
}
