package factories

import (
	"errors"

	"github.com/google/uuid"

	"hw02_kpo/domain/entities"
	"hw02_kpo/domain/enums"
)

type CategoryFactory struct{}

func (CategoryFactory) CreateCategory(id uuid.UUID, operationType enums.OperationType, name string) (*entities.Category, error) {
	if id == uuid.Nil {
		return nil, errors.New("id is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}
	if operationType != enums.OperationTypeIncome && operationType != enums.OperationTypeExpense {
		return nil, errors.New("type is invalid")
	}
	return &entities.Category{
		ID:   id,
		Type: operationType,
		Name: name,
	}, nil
}
