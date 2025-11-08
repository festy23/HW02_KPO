package entities

import "github.com/google/uuid"

type BankAccount struct {
	ID      uuid.UUID
	Name    string
	Balance float64
}
