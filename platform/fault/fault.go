package fault

import "errors"

var (
	NotFound     = errors.New("not found")
	Conflict     = errors.New("conflict")
	Invalid      = errors.New("invalid input")
	Unauthorized = errors.New("unauthorized")
	Permanent    = errors.New("permanent message error")
)
