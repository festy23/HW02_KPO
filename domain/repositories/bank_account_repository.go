package repositories

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
)

type BankAccountRepository interface {
	Create(ctx context.Context, account *entities.BankAccount) error
	Update(ctx context.Context, account *entities.BankAccount) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.BankAccount, error)
	List(ctx context.Context) ([]*entities.BankAccount, error)
}
