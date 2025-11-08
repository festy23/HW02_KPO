package exporters

import (
	"context"
	"fmt"
	"time"

	appexporters "hw02_kpo/application/exporters"
	"hw02_kpo/application/facades"
	appimporters "hw02_kpo/application/importers"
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
	var data appimporters.Dataset

	accounts, err := e.bankFacade.ListBankAccounts(ctx)
	if err != nil {
		return appimporters.Dataset{}, err
	}
	for _, acc := range accounts {
		data.BankAccounts = append(data.BankAccounts, appimporters.BankAccountRecord{
			ID:      acc.ID.String(),
			Name:    acc.Name,
			Balance: acc.Balance,
		})
	}

	categories, err := e.categoryFacade.ListCategories(ctx)
	if err != nil {
		return appimporters.Dataset{}, err
	}
	for _, cat := range categories {
		data.Categories = append(data.Categories, appimporters.CategoryRecord{
			ID:   cat.ID.String(),
			Type: string(cat.Type),
			Name: cat.Name,
		})
	}

	operations, err := e.operationFacade.ListOperations(ctx, facades.OperationFilter{})
	if err != nil {
		return appimporters.Dataset{}, err
	}
	for _, op := range operations {
		data.Operations = append(data.Operations, appimporters.OperationRecord{
			ID:            op.ID.String(),
			Type:          string(op.Type),
			BankAccountID: op.BankAccountID.String(),
			Amount:        op.Amount,
			Date:          op.Date.Format(time.RFC3339),
			Description:   op.Description,
			CategoryID:    op.CategoryID.String(),
		})
	}

	return data, nil
}
