package factories

import (
	"errors"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
)

type BankAccountFactory struct{}

func (BankAccountFactory) CreateBankAccount(id uuid.UUID, name string, balance float64) (*entities.BankAccount, error) {
	if id == uuid.Nil {
		return nil, errors.New("id is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	if balance < 0 {
		return nil, errors.New("balance must be non-negative")
	}
	return &entities.BankAccount{
		ID:      id,
		Name:    name,
		Balance: balance,
	}, nil
}
