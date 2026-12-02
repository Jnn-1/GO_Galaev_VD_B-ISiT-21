package repository

import (
	"database/sql"
	"errors"

	"project/internal/models"
)

var ErrUserExists = errors.New("пользователь с таким email уже есть")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(email string, passwordHash string) (int64, error) {
	_, err := r.GetByEmail(email)
	if err == nil {
		return 0, ErrUserExists
	}
	if err != ErrNotFound {
		return 0, err
	}

	res, err := r.db.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		email, passwordHash,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *UserRepository) GetByEmail(email string) (models.User, error) {
	var u models.User
	err := r.db.QueryRow("SELECT id, email, password_hash FROM users WHERE email = ?", email).
		Scan(&u.ID, &u.Email, &u.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	return u, err
}
