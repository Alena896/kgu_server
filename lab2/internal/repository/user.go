package repository

import (
	"database/sql"
	"kgu_server/internal/models"
)

func (r *ExpenseRepository) CreateUser(u *models.User) error {
	query := "INSERT INTO users (email, password_hash) VALUES (?, ?)"
	_, err := r.db.Exec(query, u.Email, u.PasswordHash)
	return err
}

func (r *ExpenseRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow("SELECT id, email, password_hash FROM users WHERE email = ?", email).Scan(&user.Id, &user.Email, &user.PasswordHash)
	if err == sql.ErrNoRows {
	}
	return &user, err
}
