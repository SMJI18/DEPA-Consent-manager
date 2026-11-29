package models

import (
	"context"
	"time"
)

type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Phone          string    `json:"phone"`
	FullName       string    `json:"full_name"`
	UserType       string    `json:"user_type"`
	Status         string    `json:"status"`
	PasswordHash   string    `json:"-"`
	OrganizationID string    `json:"organization_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (u User) Role() string {
	if u.UserType == "admin" {
		return "institution_admin"
	}
	return u.UserType
}

func scanUser(row rowScanner) (*User, error) {
	var u User
	if err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Phone,
		&u.FullName,
		&u.UserType,
		&u.Status,
		&u.PasswordHash,
		&u.OrganizationID,
		&u.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUserByID(id string) (*User, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanUser(db.QueryRow(
		context.Background(),
		`SELECT id, email, COALESCE(phone, ''), COALESCE(full_name, ''), user_type, status, password_hash, COALESCE(organization_id::text, ''), created_at
		 FROM users WHERE id = $1`, id,
	))
}

func GetUserByEmail(email string) (*User, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanUser(db.QueryRow(
		context.Background(),
		`SELECT id, email, COALESCE(phone, ''), COALESCE(full_name, ''), user_type, status, password_hash, COALESCE(organization_id::text, ''), created_at
		 FROM users WHERE lower(email) = lower($1)`, email,
	))
}

func CreateUser(u User) (*User, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanUser(db.QueryRow(
		context.Background(),
		`INSERT INTO users (email, phone, full_name, user_type, status, password_hash, organization_id)
		 VALUES (lower($1), $2, $3, $4, $5, $6, NULLIF($7, '')::uuid)
		 RETURNING id, email, COALESCE(phone, ''), COALESCE(full_name, ''), user_type, status, password_hash, COALESCE(organization_id::text, ''), created_at`,
		u.Email,
		u.Phone,
		u.FullName,
		u.UserType,
		u.Status,
		u.PasswordHash,
		u.OrganizationID,
	))
}
