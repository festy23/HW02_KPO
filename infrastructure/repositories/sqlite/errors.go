package sqlite

import "errors"

var (
	ErrNotFound      = errors.New("sqlite repository: entity not found")
	ErrAlreadyExists = errors.New("sqlite repository: entity already exists")
)
