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

func GetUserByEmail(ctx context.Context, email string) (*User, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanUser(db.QueryRow(
		ctx,
		`SELECT id, email, COALESCE(phone, ''), COALESCE(full_name, ''), user_type, status, password_hash, COALESCE(organization_id::text, ''), created_at
		 FROM users WHERE lower(email) = lower($1)`, email,
	))
}

func CreateUser(u User) (*User, error) {
	return CreateAuditedUser(context.Background(), u, AuditActor{Kind: "user", Role: u.UserType})
}

func VerifiedRecipientEmail(id string) (string, error) {
	db, err := getDB()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var email string
	err = db.QueryRow(ctx, `SELECT email FROM users WHERE id=$1 AND status='active' AND email_verified_at IS NOT NULL`, id).Scan(&email)
	return email, err
}

func CreateAuditedUser(ctx context.Context, u User, actor AuditActor) (*User, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	created, err := scanUser(tx.QueryRow(
		ctx,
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
	if err != nil {
		return nil, err
	}
	actor.ID = created.ID
	if err := actor.append(ctx, tx, "account_registered", "account", actor.ID, nil); err != nil {
		return nil, err
	}
	return created, tx.Commit(ctx)
}
