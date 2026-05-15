package sharedentities

import "errors"

var (
	ErrInvalidCredentials = errors.New("Invalid credentials")
	ErrInvalidContent     = errors.New("Invalid content")
	ErrInternalServer     = errors.New("Internal server error")
	ErrCreateUser         = errors.New("Error creating user")
)
