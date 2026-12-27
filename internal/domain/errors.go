package domain

import "errors"

var (
	ErrBlocked = errors.New("request blocked by site")

	ErrNotFound = errors.New("resource not found")
)
