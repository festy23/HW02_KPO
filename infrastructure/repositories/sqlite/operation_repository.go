package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
	"hw02_kpo/domain/repositories"
)

type OperationRepository struct {
	db *sql.DB
}

func NewOperationRepository(db *sql.DB) *OperationRepository {
	return &OperationRepository{db: db}
}

func (r *OperationRepository) Create(ctx context.Context, operation *entities.Operation) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO operations (
			id,
			type,
			bank_account_id,
			amount,
			date,
			description,
			category_id
		) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		operation.ID.String(),
		operation.Type,
		operation.BankAccountID.String(),
		operation.Amount,
		operation.Date.Format(time.RFC3339Nano),
		nullableString(operation.Description),
		operation.CategoryID.String(),
	)
	if isUniqueViolation(err) {
		return ErrAlreadyExists
	}
	return err
}

func (r *OperationRepository) Update(ctx context.Context, operation *entities.Operation) error {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE operations SET
			type = ?,
			bank_account_id = ?,
			amount = ?,
			date = ?,
			description = ?,
			category_id = ?
		WHERE id = ?`,
		operation.Type,
		operation.BankAccountID.String(),
		operation.Amount,
		operation.Date.Format(time.RFC3339Nano),
		nullableString(operation.Description),
		operation.CategoryID.String(),
		operation.ID.String(),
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

func (r *OperationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(
		ctx,
		`DELETE FROM operations WHERE id = ?`,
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

func (r *OperationRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Operation, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			id,
			type,
			bank_account_id,
			amount,
			date,
			description,
			category_id
		FROM operations
		WHERE id = ?`,
		id.String(),
	)

	return scanOperation(row)
}

func (r *OperationRepository) List(ctx context.Context, filter repositories.OperationFilter) ([]*entities.Operation, error) {
	query := strings.Builder{}
	query.WriteString(`SELECT
		id,
		type,
		bank_account_id,
		amount,
		date,
		description,
		category_id
	FROM operations`)

	var (
		conditions []string
		args       []any
	)

	if filter.BankAccountID != nil {
		conditions = append(conditions, "bank_account_id = ?")
		args = append(args, filter.BankAccountID.String())
	}
	if filter.CategoryID != nil {
		conditions = append(conditions, "category_id = ?")
		args = append(args, filter.CategoryID.String())
	}
	if filter.Type != nil {
		conditions = append(conditions, "type = ?")
		args = append(args, string(*filter.Type))
	}
	if filter.DateFrom != nil {
		conditions = append(conditions, "date >= ?")
		args = append(args, filter.DateFrom.Format(time.RFC3339Nano))
	}
	if filter.DateTo != nil {
		conditions = append(conditions, "date <= ?")
		args = append(args, filter.DateTo.Format(time.RFC3339Nano))
	}

	if len(conditions) > 0 {
		query.WriteString(" WHERE ")
		query.WriteString(strings.Join(conditions, " AND "))
	}

	query.WriteString(" ORDER BY date")

	rows, err := r.db.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var operations []*entities.Operation
	for rows.Next() {
		op, err := scanOperation(rows)
		if err != nil {
			return nil, err
		}
		operations = append(operations, op)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return operations, nil
}

func scanOperation(scanner interface {
	Scan(dest ...any) error
}) (*entities.Operation, error) {
	var (
		rawID            string
		rawType          string
		rawBankAccountID string
		rawAmount        float64
		rawDate          string
		rawDescription   sql.NullString
		rawCategoryID    string
	)

	if err := scanner.Scan(
		&rawID,
		&rawType,
		&rawBankAccountID,
		&rawAmount,
		&rawDate,
		&rawDescription,
		&rawCategoryID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	id, err := uuid.Parse(rawID)
	if err != nil {
		return nil, err
	}

	bankAccountID, err := uuid.Parse(rawBankAccountID)
	if err != nil {
		return nil, err
	}

	categoryID, err := uuid.Parse(rawCategoryID)
	if err != nil {
		return nil, err
	}

	date, err := time.Parse(time.RFC3339Nano, rawDate)
	if err != nil {
		return nil, err
	}

	description := ""
	if rawDescription.Valid {
		description = rawDescription.String
	}

	return &entities.Operation{
		ID:            id,
		Type:          enums.OperationType(rawType),
		BankAccountID: bankAccountID,
		Amount:        rawAmount,
		Date:          date,
		Description:   description,
		CategoryID:    categoryID,
	}, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
