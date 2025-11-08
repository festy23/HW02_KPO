package usecases

import (
	"context"

	"hw02_kpo/application/facades"
)

type ListBankAccountsCommand struct {
	Facade *facades.BankAccountFacade
	Result []facades.BankAccount
}

func (c *ListBankAccountsCommand) Name() string {
	return "ListBankAccounts"
}

func (c *ListBankAccountsCommand) Execute(ctx context.Context) error {
	accounts, err := c.Facade.ListBankAccounts(ctx)
	if err != nil {
		return err
	}

	c.Result = accounts
	return nil
}
