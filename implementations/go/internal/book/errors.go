package book

import "errors"

var ErrInvalidID = errors.New("invalid id")
var ErrUserDontHavePermissionToView = errors.New("user don't have permission to view this item")
var ErrEmptyBookBulk = errors.New("at least one book must be provided")
var ErrInvalidRating = errors.New("rating must not be zero")
