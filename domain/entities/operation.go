package domain

import (
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/enums"
)

type Operation struct {
	ID            uuid.UUID
	Type          enums.OperationType
	BankAccountID uuid.UUID
	Ammount       float64
	Date          time.Time
	Description   string
	CategoryID    uuid.UUID
}
