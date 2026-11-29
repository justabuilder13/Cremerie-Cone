package models

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type User struct {
	ID             int64
	Name           string
	Email          string
	HashedPassword []byte
	Created        time.Time
}

type UserModel struct {
	DB *sql.DB
}

func (m *UserModel) Insert(name, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		panic(fmt.Errorf("hash password: %w", err))
	}

	stmt := `
		INSERT INTO users (name, email, hashed_password, created)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`

	_, err = m.DB.Exec(stmt, name, email, string(hashedPassword))
	if err != nil {
		var sqliteError *sqlite.Error
		if errors.As(err, &sqliteError) && sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return ErrDuplicateEmail
		}
		panic(fmt.Errorf("insert user: %w", err))
	}

	return nil
}

func (m *UserModel) Get(id int64) (User, error) {
	stmt := `
		SELECT id, name, email, hashed_password, created
		FROM users
		WHERE id = ?
	`

	var user User

	err := m.DB.QueryRow(stmt, id).Scan(&user.ID, &user.Name, &user.Email, &user.HashedPassword, &user.Created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		panic(fmt.Errorf("query user %d: %w", id, err))
	}

	return user, nil
}

func (m *UserModel) HasReviewedShop(id, shopID int64) bool {
	var hasReviewed bool

	err := m.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM reviews
			WHERE user_id = ? AND shop_id = ?
		)
	`, id, shopID).Scan(&hasReviewed)
	if err != nil {
		panic(fmt.Errorf("check whether user %d reviewed shop %d: %w", id, shopID, err))
	}

	return hasReviewed
}

func (m *UserModel) AddFavorite(id, shopID int64) error {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin adding shop %d to user %d favorites: %w", shopID, id, err))
	}
	defer tx.Rollback()

	if !recordExists(tx, "users", id) {
		return ErrUserNotFound
	}
	if !recordExists(tx, "shops", shopID) {
		return ErrShopNotFound
	}

	_, err = tx.Exec(`
		INSERT INTO favorites (user_id, shop_id)
		VALUES (?, ?)
		ON CONFLICT (user_id, shop_id) DO NOTHING
	`, id, shopID)
	if err != nil {
		panic(fmt.Errorf("add shop %d to user %d favorites: %w", shopID, id, err))
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit adding shop %d to user %d favorites: %w", shopID, id, err))
	}

	return nil
}

func (m *UserModel) RemoveFavorite(id, shopID int64) error {
	tx, err := m.DB.Begin()
	if err != nil {
		panic(fmt.Errorf("begin removing shop %d from user %d favorites: %w", shopID, id, err))
	}
	defer tx.Rollback()

	if !recordExists(tx, "users", id) {
		return ErrUserNotFound
	}
	if !recordExists(tx, "shops", shopID) {
		return ErrShopNotFound
	}

	_, err = tx.Exec(`
		DELETE FROM favorites
		WHERE user_id = ? AND shop_id = ?
	`, id, shopID)
	if err != nil {
		panic(fmt.Errorf("remove shop %d from user %d favorites: %w", shopID, id, err))
	}

	if err := tx.Commit(); err != nil {
		panic(fmt.Errorf("commit removing shop %d from user %d favorites: %w", shopID, id, err))
	}

	return nil
}

func (m *UserModel) HasFavoritedShop(id, shopID int64) bool {
	var hasFavorited bool

	err := m.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1
			FROM favorites
			WHERE user_id = ? AND shop_id = ?
		)
	`, id, shopID).Scan(&hasFavorited)
	if err != nil {
		panic(fmt.Errorf("check whether user %d favorited shop %d: %w", id, shopID, err))
	}

	return hasFavorited
}

func (m *UserModel) Update(id int64, name, email string) error {
	stmt := `
		UPDATE users
		SET name = ?, email = ?
		WHERE id = ?
	`

	result, err := m.DB.Exec(stmt, name, email, id)
	if err != nil {
		var sqliteError *sqlite.Error
		if errors.As(err, &sqliteError) && sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return ErrDuplicateEmail
		}
		panic(fmt.Errorf("update user %d: %w", id, err))
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(fmt.Errorf("get updated user %d row count: %w", id, err))
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (m *UserModel) UpdatePassword(id int64, oldPassword, newPassword string) error {
	var oldHash []byte

	stmt := `
		SELECT hashed_password
		FROM users
		WHERE id = ?
	`

	err := m.DB.QueryRow(stmt, id).Scan(&oldHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		panic(fmt.Errorf("query user %d password: %w", id, err))
	}

	err = bcrypt.CompareHashAndPassword(oldHash, []byte(oldPassword))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return ErrInvalidCredentials
		}
		panic(fmt.Errorf("compare user %d password hash: %w", id, err))
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.MinCost)
	if err != nil {
		panic(fmt.Errorf("hash user %d password: %w", id, err))
	}

	stmt = `
		UPDATE users
		SET hashed_password = ?
		WHERE id = ? AND hashed_password = ?
	`

	result, err := m.DB.Exec(stmt, string(newHash), id, string(oldHash))
	if err != nil {
		panic(fmt.Errorf("update user %d password: %w", id, err))
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(fmt.Errorf("get user %d password update row count: %w", id, err))
	}
	if rowsAffected == 0 {
		var exists bool
		if err := m.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)", id).Scan(&exists); err != nil {
			panic(fmt.Errorf("check user %d after password update conflict: %w", id, err))
		}
		if !exists {
			return ErrUserNotFound
		}
		return ErrInvalidCredentials
	}

	return nil
}

func (m *UserModel) Delete(id int64) error {
	result, err := m.DB.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		panic(fmt.Errorf("delete user %d: %w", id, err))
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		panic(fmt.Errorf("get deleted user %d row count: %w", id, err))
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (m *UserModel) Authenticate(email, password string) (userID int64, err error) {
	var hashedPassword []byte

	stmt := `
		SELECT id, hashed_password
		FROM users
		WHERE email = ?
	`

	err = m.DB.QueryRow(stmt, email).Scan(&userID, &hashedPassword)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrInvalidCredentials
		}
		panic(fmt.Errorf("query user credentials: %w", err))
	}

	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return 0, ErrInvalidCredentials
		}
		panic(fmt.Errorf("compare password hash: %w", err))
	}

	return userID, nil
}
