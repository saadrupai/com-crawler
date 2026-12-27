package domain

import "errors"

var (
	// ErrBlocked means the site refused the request (bot protection or rate limit).
	ErrBlocked = errors.New("request blocked by site")
	// ErrNotFound means the resource does not exist, e.g. a discontinued product.
	ErrNotFound = errors.New("resource not found")
)
