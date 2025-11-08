package facades

import (
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/enums"
)

type OperationType = enums.OperationType

const (
	OperationTypeIncome  OperationType = enums.OperationTypeIncome
	OperationTypeExpense OperationType = enums.OperationTypeExpense
)

type BankAccount struct {
	ID      uuid.UUID
	Name    string
	Balance float64
}

type Category struct {
	ID   uuid.UUID
	Type OperationType
	Name string
}

type Operation struct {
	ID            uuid.UUID
	Type          OperationType
	BankAccountID uuid.UUID
	Amount        float64
	Date          time.Time
	Description   string
	CategoryID    uuid.UUID
}

type OperationFilter struct {
	BankAccountID *uuid.UUID
	CategoryID    *uuid.UUID
	Type          *OperationType
	DateFrom      *time.Time
	DateTo        *time.Time
}
