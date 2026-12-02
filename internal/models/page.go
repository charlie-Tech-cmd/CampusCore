package models

import "errors"

const (
	DefaultPageLimit = 50
	MaxPageLimit     = 100
	MaxPageOffset    = 100000
)

type PageRequest struct {
	Limit  int
	Offset int
}

func (p PageRequest) Validate() error {
	if p.Limit < 1 || p.Limit > MaxPageLimit {
		return errors.New("page limit is outside the allowed range")
	}
	if p.Offset < 0 || p.Offset > MaxPageOffset {
		return errors.New("page offset is outside the allowed range")
	}
	return nil
}

type PageResult[T any] struct {
	Items   []T
	Limit   int
	Offset  int
	HasMore bool
}
