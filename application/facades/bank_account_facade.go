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

func NewBankAccountFacade(repo repositories.BankAccountRepository) *BankAccountFacade {
	return &BankAccountFacade{
		repo:    repo,
		factory: factories.BankAccountFactory{},
	}
}

func (f *BankAccountFacade) CreateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) (*BankAccount, error) {
	account, err := f.factory.CreateBankAccount(id, name, balance)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Create(ctx, account); err != nil {
		return nil, err
	}

	dto := toBankAccount(account)
	return &dto, nil
}

func (f *BankAccountFacade) UpdateBankAccount(ctx context.Context, id uuid.UUID, name string, balance float64) (*BankAccount, error) {
	account, err := f.factory.CreateBankAccount(id, name, balance)
	if err != nil {
		return nil, err
	}

	if err := f.repo.Update(ctx, account); err != nil {
		return nil, err
	}

	dto := toBankAccount(account)
	return &dto, nil
}

func (f *BankAccountFacade) DeleteBankAccount(ctx context.Context, id uuid.UUID) error {
	return f.repo.Delete(ctx, id)
}

func (f *BankAccountFacade) GetBankAccount(ctx context.Context, id uuid.UUID) (*BankAccount, error) {
	account, err := f.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dto := toBankAccount(account)
	return &dto, nil
}

func (f *BankAccountFacade) ListBankAccounts(ctx context.Context) ([]BankAccount, error) {
	accounts, err := f.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	return toBankAccounts(accounts), nil
}

func toBankAccount(account *entities.BankAccount) BankAccount {
	if account == nil {
		return BankAccount{}
	}
	return BankAccount{
		ID:      account.ID,
		Name:    account.Name,
		Balance: account.Balance,
	}
}

func toBankAccounts(accounts []*entities.BankAccount) []BankAccount {
	result := make([]BankAccount, 0, len(accounts))
	for _, account := range accounts {
		result = append(result, toBankAccount(account))
	}
	return result
}
