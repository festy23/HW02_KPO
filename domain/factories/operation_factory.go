package factories

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type OperationFactory struct{}

func (OperationFactory) CreateOperation(
	id uuid.UUID,
	operationType enums.OperationType,
	bankAccountID uuid.UUID,
	ammount float64,
	date time.Time,
	description string,
	categoryID uuid.UUID,
) (*entities.Operation, error) {
	if id == uuid.Nil {
		return nil, errors.New("id is required")
	}
	if bankAccountID == uuid.Nil {
		return nil, errors.New("bank account id is required")
	}
	if categoryID == uuid.Nil {
		return nil, errors.New("category id is required")
	}
	if operationType != enums.OperationTypeIncome && operationType != enums.OperationTypeExpense {
		return nil, errors.New("operation type is invalid")
	}
	if ammount < 0 {
		return nil, errors.New("ammount must be non-negative")
	}
	if date.IsZero() {
		return nil, errors.New("date is required")
	}

	return &entities.Operation{
		ID:            id,
		Type:          operationType,
		BankAccountID: bankAccountID,
		Ammount:       ammount,
		Date:          date,
		Description:   description,
		CategoryID:    categoryID,
	}, nil
}
