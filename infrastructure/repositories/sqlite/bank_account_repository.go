package sqlite

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
)

type BankAccountRepository struct {
	db *sql.DB
}

func NewBankAccountRepository(db *sql.DB) *BankAccountRepository {
	return &BankAccountRepository{db: db}
}

func (r *BankAccountRepository) Create(ctx context.Context, account *entities.BankAccount) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO bank_accounts (id, name, balance) VALUES (?, ?, ?)`,
		account.ID.String(),
		account.Name,
		account.Balance,
	)
	if isUniqueViolation(err) {
		return ErrAlreadyExists
	}
	return err
}

func (r *BankAccountRepository) Update(ctx context.Context, account *entities.BankAccount) error {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE bank_accounts SET name = ?, balance = ? WHERE id = ?`,
		account.Name,
		account.Balance,
		account.ID.String(),
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *BankAccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(
		ctx,
		`DELETE FROM bank_accounts WHERE id = ?`,
		id.String(),
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *BankAccountRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.BankAccount, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, balance FROM bank_accounts WHERE id = ?`,
		id.String(),
	)

	var (
		rawID string
		acc   entities.BankAccount
	)
	if err := row.Scan(&rawID, &acc.Name, &acc.Balance); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	parsedID, err := uuid.Parse(rawID)
	if err != nil {
		return nil, err
	}

	acc.ID = parsedID
	return &acc, nil
}

func (r *BankAccountRepository) List(ctx context.Context) ([]*entities.BankAccount, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, name, balance FROM bank_accounts ORDER BY name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*entities.BankAccount
	for rows.Next() {
		var (
			rawID string
			acc   entities.BankAccount
		)

		if err := rows.Scan(&rawID, &acc.Name, &acc.Balance); err != nil {
			return nil, err
		}

		parsedID, err := uuid.Parse(rawID)
		if err != nil {
			return nil, err
		}

		acc.ID = parsedID
		accountCopy := acc
		accounts = append(accounts, &accountCopy)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}
