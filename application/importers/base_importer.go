package importers

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type BankAccountWriter interface {
	CreateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) (*entities.BankAccount, error)
	UpdateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) (*entities.BankAccount, error)
}

type CategoryWriter interface {
	CreateCategory(ctx context.Context, id uuid.UUID, operationType enums.OperationType, name string) (*entities.Category, error)
	UpdateCategory(ctx context.Context, id uuid.UUID, operationType enums.OperationType, name string) (*entities.Category, error)
}

type OperationWriter interface {
	CreateOperation(ctx context.Context, id uuid.UUID, operationType enums.OperationType, bankAccountID uuid.UUID, amount float64, date time.Time, description string, categoryID uuid.UUID) (*entities.Operation, error)
	UpdateOperation(ctx context.Context, id uuid.UUID, operationType enums.OperationType, bankAccountID uuid.UUID, amount float64, date time.Time, description string, categoryID uuid.UUID) (*entities.Operation, error)
}

type Dataset struct {
	BankAccounts []BankAccountRecord `json:"bank_accounts"`
	Categories   []CategoryRecord    `json:"categories"`
	Operations   []OperationRecord   `json:"operations"`
}

type BankAccountRecord struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

type CategoryRecord struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
}

type OperationRecord struct {
	ID            string  `json:"id"`
	Type          string  `json:"type"`
	BankAccountID string  `json:"bank_account_id"`
	Amount        float64 `json:"amount"`
	Date          string  `json:"date"`
	Description   string  `json:"description"`
	CategoryID    string  `json:"category_id"`
}

type Importer interface {
	Import(ctx context.Context, path string) error
}

type baseImporter struct {
	bankWriter      BankAccountWriter
	categoryWriter  CategoryWriter
	operationWriter OperationWriter
	parseFn         func([]byte) (Dataset, error)
}

func NewBaseImporter(
	bank BankAccountWriter,
	category CategoryWriter,
	operation OperationWriter,
	parse func([]byte) (Dataset, error),
) *baseImporter {
	return &baseImporter{
		bankWriter:      bank,
		categoryWriter:  category,
		operationWriter: operation,
		parseFn:         parse,
	}
}

func (i *baseImporter) Import(ctx context.Context, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	if i.parseFn == nil {
		return fmt.Errorf("no parser configured")
	}

	data, err := i.parseFn(content)
	if err != nil {
		return fmt.Errorf("parse file: %w", err)
	}

	if err := i.persistBankAccounts(ctx, data.BankAccounts); err != nil {
		return err
	}
	if err := i.persistCategories(ctx, data.Categories); err != nil {
		return err
	}
	if err := i.persistOperations(ctx, data.Operations); err != nil {
		return err
	}

	return nil
}

func (i *baseImporter) persistBankAccounts(ctx context.Context, records []BankAccountRecord) error {
	for _, record := range records {
		id, err := uuid.Parse(record.ID)
		if err != nil {
			return fmt.Errorf("bank account id %q: %w", record.ID, err)
		}

		if _, err := i.bankWriter.CreateBankAccount(ctx, id, record.Name, record.Balance); err != nil {
			if _, err = i.bankWriter.UpdateBankAccount(ctx, id, record.Name, record.Balance); err != nil {
				return fmt.Errorf("bank account %s: %w", record.ID, err)
			}
		}
	}

	return nil
}

func (i *baseImporter) persistCategories(ctx context.Context, records []CategoryRecord) error {
	for _, record := range records {
		id, err := uuid.Parse(record.ID)
		if err != nil {
			return fmt.Errorf("category id %q: %w", record.ID, err)
		}

		opType := enums.OperationType(record.Type)
		if opType != enums.OperationTypeIncome && opType != enums.OperationTypeExpense {
			return fmt.Errorf("category %s: invalid type %q", record.ID, record.Type)
		}

		if _, err := i.categoryWriter.CreateCategory(ctx, id, opType, record.Name); err != nil {
			if _, err = i.categoryWriter.UpdateCategory(ctx, id, opType, record.Name); err != nil {
				return fmt.Errorf("category %s: %w", record.ID, err)
			}
		}
	}

	return nil
}

func (i *baseImporter) persistOperations(ctx context.Context, records []OperationRecord) error {
	for _, record := range records {
		id, err := uuid.Parse(record.ID)
		if err != nil {
			return fmt.Errorf("operation id %q: %w", record.ID, err)
		}
		accountID, err := uuid.Parse(record.BankAccountID)
		if err != nil {
			return fmt.Errorf("operation %s bank account id: %w", record.ID, err)
		}
		categoryID, err := uuid.Parse(record.CategoryID)
		if err != nil {
			return fmt.Errorf("operation %s category id: %w", record.ID, err)
		}

		opType := enums.OperationType(record.Type)
		if opType != enums.OperationTypeIncome && opType != enums.OperationTypeExpense {
			return fmt.Errorf("operation %s invalid type %q", record.ID, record.Type)
		}

		date, err := time.Parse(time.RFC3339, record.Date)
		if err != nil {
			return fmt.Errorf("operation %s invalid date %q: %w", record.ID, record.Date, err)
		}

		if _, err := i.operationWriter.CreateOperation(
			ctx,
			id,
			opType,
			accountID,
			record.Amount,
			date,
			record.Description,
			categoryID,
		); err != nil {
			if _, err = i.operationWriter.UpdateOperation(
				ctx,
				id,
				opType,
				accountID,
				record.Amount,
				date,
				record.Description,
				categoryID,
			); err != nil {
				return fmt.Errorf("operation %s: %w", record.ID, err)
			}
		}
	}

	return nil
}
