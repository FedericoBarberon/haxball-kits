package repository

import (
	"context"
	"errors"
	"fmt"
	"haxball-kits/internal/domain"
)

type ShirtRepository interface {
	List(ctx context.Context, page, pageSize int) ([]domain.Shirt, error)
	Create(ctx context.Context, s domain.Shirt) error
	Total(ctx context.Context) (int, error)
	Get(ctx context.Context, id string) (domain.Shirt, error)
	DeleteOwned(ctx context.Context, id, ownerTokenHash string) error
}

var (
	ErrNotFound      = errors.New("Shirt not found")
	ErrAlreadyExists = errors.New("Shirt already exists")
	ErrNotOwner      = errors.New("Shirt is not owned by the provided token")
)

type UnknownError struct {
	Err error
}

func (u UnknownError) Error() string {
	return fmt.Sprintf("An unknown error happened: %s", u.Err)
}

func (u UnknownError) Unwrap() error {
	return u.Err
}
