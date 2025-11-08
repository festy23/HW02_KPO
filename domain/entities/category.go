package entities

import (
	"github.com/google/uuid"

	"hw02_kpo/domain/enums"
)

type Category struct {
	ID   uuid.UUID
	Type enums.OperationType
	Name string
}

func (c *Category) Accept(visitor Visitor) {
	if visitor == nil {
		return
	}
	visitor.VisitCategory(c)
}
