package facades

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/repositories"
)

type ReconciliationFacade struct {
	bankAccounts repositories.BankAccountRepository
	operations   repositories.OperationRepository
}

func NewReconciliationFacade(
	bankAccounts repositories.BankAccountRepository,
	operations repositories.OperationRepository,
) *ReconciliationFacade {
	return &ReconciliationFacade{
		bankAccounts: bankAccounts,
		operations:   operations,
	}
}

func (f *ReconciliationFacade) ReconcileBankAccountBalance(ctx context.Context, accountID uuid.UUID) error {
	account, err := f.bankAccounts.GetByID(ctx, accountID)
	if err != nil {
		return err
	}

	filter := repositories.OperationFilter{
		BankAccountID: &accountID,
	}
	operations, err := f.operations.List(ctx, filter)
	if err != nil {
		return err
	}

	var balance float64
	for _, op := range operations {
		switch op.Type {
		case enums.OperationTypeIncome:
			balance += op.Amount
		case enums.OperationTypeExpense:
			balance -= op.Amount
		}
	}

	if balance < 0 {
		balance = 0
	}

	account.Balance = balance
	return f.bankAccounts.Update(ctx, account)
}
