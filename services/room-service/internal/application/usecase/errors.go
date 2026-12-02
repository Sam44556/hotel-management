package usecase

import "errors"

var (
	ErrInvalidPagination        = errors.New("invalid pagination parameters")
	ErrCannotDeleteOccupiedRoom = errors.New(
		"cannot delete an occupied room",
	)
)
