package facades

import (
	"context"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/factories"
	"hw02_kpo/domain/repositories"
)

type BankAccountFacade struct {
	repo    repositories.BankAccountRepository
	factory factories.BankAccountFactory
}

func NewBankAccountFacade(repo repositories.BankAccountRepository, factory factories.BankAccountFactory) *BankAccountFacade {
	return &BankAccountFacade{
		repo:    repo,
		factory: factory,
	}
}

func (f *BankAccountFacade) CreateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) (*entities.BankAccount, error) {
	account, err := f.factory.CreateBankAccount(id, name, balance)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Create(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

func (f *BankAccountFacade) UpdateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) (*entities.BankAccount, error) {
	account, err := f.factory.CreateBankAccount(id, name, balance)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Update(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

func (f *BankAccountFacade) DeleteBankAccount(ctx context.Context, id uuid.UUID) error {
	return f.repo.Delete(ctx, id)
}

func (f *BankAccountFacade) GetBankAccount(ctx context.Context, id uuid.UUID) (*entities.BankAccount, error) {
	return f.repo.GetByID(ctx, id)
}

func (f *BankAccountFacade) ListBankAccounts(ctx context.Context) ([]*entities.BankAccount, error) {
	return f.repo.List(ctx)
}
