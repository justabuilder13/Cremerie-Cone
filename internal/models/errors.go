package models

import (
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrUserNotFound         = errors.New("models: user not found")
	ErrShopNotFound         = errors.New("models: shop not found")
	ErrProvinceNotFound     = errors.New("models: province not found")
	ErrCityNotFound         = errors.New("models: city not found")
	ErrCityProvinceMismatch = errors.New("models: city does not belong to province")
	ErrCategoryNotFound     = errors.New("models: category not found")
	ErrShopNotOwned         = errors.New("models: shop not owned by user")
	ErrInvalidCredentials   = errors.New("models: invalid credentials")
	ErrDuplicateEmail       = errors.New("models: duplicate email")
	ErrDuplicateReview      = errors.New("models: duplicate review")
	ErrShopOwnerReview      = errors.New("models: shop owner cannot review shop")
)

type queryRower interface {
	QueryRow(query string, args ...any) *sql.Row
}

func recordExists(q queryRower, table string, id int64) bool {
	var exists bool
	err := q.QueryRow(fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM %s WHERE id = ?)", table), id).Scan(&exists)
	if err != nil {
		panic(fmt.Errorf("check %s record %d exists: %w", table, id, err))
	}
	return exists
}
