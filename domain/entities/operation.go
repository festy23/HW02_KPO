package entities

import (
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/enums"
)

type Operation struct {
	ID            uuid.UUID
	Type          enums.OperationType
	BankAccountID uuid.UUID
	Amount        float64
	Date          time.Time
	Description   string
	CategoryID    uuid.UUID
}

func (o *Operation) Accept(visitor Visitor) {
	if visitor == nil {
		return
	}
	visitor.VisitOperation(o)
}
