package entities

import "github.com/google/uuid"

type BankAccount struct {
	ID      uuid.UUID
	Name    string
	Balance float64
}

func (b *BankAccount) Accept(visitor Visitor) {
	if visitor == nil {
		return
	}
	visitor.VisitBankAccount(b)
}
