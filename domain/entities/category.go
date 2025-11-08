package domain

import "github.com/google/uuid"

type Category struct {
	ID   uuid.UUID
	Type OperationType
	Name string
}
