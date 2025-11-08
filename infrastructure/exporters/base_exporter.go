package exporters

import (
	"context"
	"fmt"
	"time"

	appexporters "hw02_kpo/application/exporters"
	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/repositories"
)

type WriterFunc func(path string, data appimporters.Dataset) error

func NewBaseExporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
	writer WriterFunc,
) appexporters.Exporter {
	return &baseExporter{
		bankFacade:      bank,
		categoryFacade:  category,
		operationFacade: operation,
		writer:          writer,
	}
}

type baseExporter struct {
	bankFacade      *facades.BankAccountFacade
	categoryFacade  *facades.CategoryFacade
	operationFacade *facades.OperationFacade
	writer          WriterFunc
}

func (e *baseExporter) Export(ctx context.Context, path string) error {
	data, err := e.collect(ctx)
	if err != nil {
		return err
	}
	if e.writer == nil {
		return fmt.Errorf("writer is not configured")
	}
	return e.writer(path, data)
}

func (e *baseExporter) collect(ctx context.Context) (appimporters.Dataset, error) {
	visitor := &collectVisitor{}

	accounts, err := e.bankFacade.ListBankAccounts(ctx)
	if err != nil {
		return appimporters.Dataset{}, err
	}
	for _, acc := range accounts {
		acc.Accept(visitor)
	}

	categories, err := e.categoryFacade.ListCategories(ctx)
	if err != nil {
		return appimporters.Dataset{}, err
	}
	for _, cat := range categories {
		cat.Accept(visitor)
	}

	operations, err := e.operationFacade.ListOperations(ctx, repositories.OperationFilter{})
	if err != nil {
		return appimporters.Dataset{}, err
	}
	for _, op := range operations {
		op.Accept(visitor)
	}

	return visitor.Dataset(), nil
}

type collectVisitor struct {
	data appimporters.Dataset
}

func (v *collectVisitor) VisitBankAccount(account *entities.BankAccount) {
	if account == nil {
		return
	}
	v.data.BankAccounts = append(v.data.BankAccounts, appimporters.BankAccountRecord{
		ID:      account.ID.String(),
		Name:    account.Name,
		Balance: account.Balance,
	})
}

func (v *collectVisitor) VisitCategory(category *entities.Category) {
	if category == nil {
		return
	}
	v.data.Categories = append(v.data.Categories, appimporters.CategoryRecord{
		ID:   category.ID.String(),
		Type: string(category.Type),
		Name: category.Name,
	})
}

func (v *collectVisitor) VisitOperation(operation *entities.Operation) {
	if operation == nil {
		return
	}
	v.data.Operations = append(v.data.Operations, appimporters.OperationRecord{
		ID:            operation.ID.String(),
		Type:          string(operation.Type),
		BankAccountID: operation.BankAccountID.String(),
		Amount:        operation.Amount,
		Date:          operation.Date.Format(time.RFC3339),
		Description:   operation.Description,
		CategoryID:    operation.CategoryID.String(),
	})
}

func (v *collectVisitor) Dataset() appimporters.Dataset {
	return v.data
}
