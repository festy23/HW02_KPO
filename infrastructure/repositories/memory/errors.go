package memory

import "errors"

var (
	ErrNotFound      = errors.New("memory repository: entity not found")
	ErrAlreadyExists = errors.New("memory repository: entity already exists")
)
