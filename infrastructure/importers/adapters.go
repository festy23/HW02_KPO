package importers

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
)

func newBankAccountWriter(facade *facades.BankAccountFacade) appimporters.BankAccountWriter {
	return bankAccountWriterAdapter{facade: facade}
}

func newCategoryWriter(facade *facades.CategoryFacade) appimporters.CategoryWriter {
	return categoryWriterAdapter{facade: facade}
}

func newOperationWriter(facade *facades.OperationFacade) appimporters.OperationWriter {
	return operationWriterAdapter{facade: facade}
}

type bankAccountWriterAdapter struct {
	facade *facades.BankAccountFacade
}

func (a bankAccountWriterAdapter) CreateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) error {
	_, err := a.facade.CreateBankAccount(ctx, id, name, balance)
	return err
}

func (a bankAccountWriterAdapter) UpdateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) error {
	_, err := a.facade.UpdateBankAccount(ctx, id, name, balance)
	return err
}

type categoryWriterAdapter struct {
	facade *facades.CategoryFacade
}

func (a categoryWriterAdapter) CreateCategory(ctx context.Context, id uuid.UUID, operationType string, name string) error {
	_, err := a.facade.CreateCategory(ctx, id, toOperationType(operationType), name)
	return err
}

func (a categoryWriterAdapter) UpdateCategory(ctx context.Context, id uuid.UUID, operationType string, name string) error {
	_, err := a.facade.UpdateCategory(ctx, id, toOperationType(operationType), name)
	return err
}

type operationWriterAdapter struct {
	facade *facades.OperationFacade
}

func (a operationWriterAdapter) CreateOperation(
	ctx context.Context,
	id uuid.UUID,
	operationType string,
	bankAccountID uuid.UUID,
	amount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) error {
	_, err := a.facade.CreateOperation(ctx, id, toOperationType(operationType), bankAccountID, amount, date, description, categoryID)
	return err
}

func (a operationWriterAdapter) UpdateOperation(
	ctx context.Context,
	id uuid.UUID,
	operationType string,
	bankAccountID uuid.UUID,
	amount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) error {
	_, err := a.facade.UpdateOperation(ctx, id, toOperationType(operationType), bankAccountID, amount, date, description, categoryID)
	return err
}

func toOperationType(raw string) facades.OperationType {
	switch strings.ToLower(raw) {
	case string(facades.OperationTypeIncome):
		return facades.OperationTypeIncome
	case string(facades.OperationTypeExpense):
		return facades.OperationTypeExpense
	default:
		return facades.OperationType(strings.ToLower(raw))
	}
}
