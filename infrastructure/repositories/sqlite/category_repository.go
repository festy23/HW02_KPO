package sqlite

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, category *entities.Category) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO categories (id, type, name) VALUES (?, ?, ?)`,
		category.ID.String(),
		category.Type,
		category.Name,
	)
	if isUniqueViolation(err) {
		return ErrAlreadyExists
	}
	return err
}

func (r *CategoryRepository) Update(ctx context.Context, category *entities.Category) error {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE categories SET type = ?, name = ? WHERE id = ?`,
		category.Type,
		category.Name,
		category.ID.String(),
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

func (r *CategoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(
		ctx,
		`DELETE FROM categories WHERE id = ?`,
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

func (r *CategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Category, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, type, name FROM categories WHERE id = ?`,
		id.String(),
	)

	var (
		rawID   string
		rawType string
		result  entities.Category
	)
	if err := row.Scan(&rawID, &rawType, &result.Name); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	parsedID, err := uuid.Parse(rawID)
	if err != nil {
		return nil, err
	}

	result.ID = parsedID
	result.Type = enums.OperationType(rawType)

	return &result, nil
}

func (r *CategoryRepository) List(ctx context.Context) ([]*entities.Category, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, type, name FROM categories ORDER BY name`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*entities.Category
	for rows.Next() {
		var (
			rawID   string
			rawType string
			entity  entities.Category
		)

		if err := rows.Scan(&rawID, &rawType, &entity.Name); err != nil {
			return nil, err
		}

		parsedID, err := uuid.Parse(rawID)
		if err != nil {
			return nil, err
		}

		entity.ID = parsedID
		entity.Type = enums.OperationType(rawType)

		copy := entity
		categories = append(categories, &copy)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
