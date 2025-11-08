package memory

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
)

type BankAccountRepository struct {
	mu     sync.RWMutex
	record map[uuid.UUID]*entities.BankAccount
}

func NewBankAccountRepository() *BankAccountRepository {
	return &BankAccountRepository{
		record: make(map[uuid.UUID]*entities.BankAccount),
	}
}

func (r *BankAccountRepository) Create(_ context.Context, account *entities.BankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.record[account.ID]; exists {
		return ErrAlreadyExists
	}

	r.record[account.ID] = cloneBankAccount(account)
	return nil
}

func (r *BankAccountRepository) Update(_ context.Context, account *entities.BankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.record[account.ID]; !exists {
		return ErrNotFound
	}

	r.record[account.ID] = cloneBankAccount(account)
	return nil
}

func (r *BankAccountRepository) Delete(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.record[id]; !exists {
		return ErrNotFound
	}

	delete(r.record, id)
	return nil
}

func (r *BankAccountRepository) GetByID(_ context.Context, id uuid.UUID) (*entities.BankAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	account, exists := r.record[id]
	if !exists {
		return nil, ErrNotFound
	}

	return cloneBankAccount(account), nil
}

func (r *BankAccountRepository) List(_ context.Context) ([]*entities.BankAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*entities.BankAccount, 0, len(r.record))
	for _, account := range r.record {
		result = append(result, cloneBankAccount(account))
	}

	return result, nil
}

func cloneBankAccount(account *entities.BankAccount) *entities.BankAccount {
	if account == nil {
		return nil
	}

	copy := *account
	return &copy
}
