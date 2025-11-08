package exporters

import (
	"context"
	"fmt"
	"time"

	"hw02_kpo/application/facades"
	"hw02_kpo/application/importers"
	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/repositories"
)

type Exporter interface {
	Export(ctx context.Context, path string) error
}

type WriteFunc func(path string, data importers.Dataset) error

type BaseExporter struct {
	bankFacade      *facades.BankAccountFacade
	categoryFacade  *facades.CategoryFacade
	operationFacade *facades.OperationFacade
	writeFn         WriteFunc
}

func NewBaseExporter(
	bank *facades.BankAccountFacade,
	category *facades.CategoryFacade,
	operation *facades.OperationFacade,
	write WriteFunc,
) *BaseExporter {
	return &BaseExporter{
		bankFacade:      bank,
		categoryFacade:  category,
		operationFacade: operation,
		writeFn:         write,
	}
}

func (e *BaseExporter) Export(ctx context.Context, path string) error {
	data, err := e.collect(ctx)
	if err != nil {
		return err
	}
	if e.writeFn == nil {
		return fmt.Errorf("write function is not configured")
	}
	return e.writeFn(path, data)
}

func (e *BaseExporter) collect(ctx context.Context) (importers.Dataset, error) {
	visitor := &collectVisitor{}

	accounts, err := e.bankFacade.ListBankAccounts(ctx)
	if err != nil {
		return importers.Dataset{}, err
	}
	for _, acc := range accounts {
		acc.Accept(visitor)
	}

	categories, err := e.categoryFacade.ListCategories(ctx)
	if err != nil {
		return importers.Dataset{}, err
	}
	for _, cat := range categories {
		cat.Accept(visitor)
	}

	operations, err := e.operationFacade.ListOperations(ctx, repositories.OperationFilter{})
	if err != nil {
		return importers.Dataset{}, err
	}
	for _, op := range operations {
		op.Accept(visitor)
	}

	return visitor.Dataset(), nil
}

type collectVisitor struct {
	data importers.Dataset
}

func (v *collectVisitor) VisitBankAccount(account *entities.BankAccount) {
	if account == nil {
		return
	}
	v.data.BankAccounts = append(v.data.BankAccounts, importers.BankAccountRecord{
		ID:      account.ID.String(),
		Name:    account.Name,
		Balance: account.Balance,
	})
}

func (v *collectVisitor) VisitCategory(category *entities.Category) {
	if category == nil {
		return
	}
	v.data.Categories = append(v.data.Categories, importers.CategoryRecord{
		ID:   category.ID.String(),
		Type: string(category.Type),
		Name: category.Name,
	})
}

func (v *collectVisitor) VisitOperation(operation *entities.Operation) {
	if operation == nil {
		return
	}
	v.data.Operations = append(v.data.Operations, importers.OperationRecord{
		ID:            operation.ID.String(),
		Type:          string(operation.Type),
		BankAccountID: operation.BankAccountID.String(),
		Amount:        operation.Amount,
		Date:          operation.Date.Format(time.RFC3339),
		Description:   operation.Description,
		CategoryID:    operation.CategoryID.String(),
	})
}

func (v *collectVisitor) Dataset() importers.Dataset {
	return v.data
}
