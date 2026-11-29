package models

import (
	"context"
	"time"
)

type Client struct {
	ID               string    `json:"id"`
	ClientID         string    `json:"client_id"`
	ClientSecretHash string    `json:"-"`
	SecretVersion    int       `json:"-"`
	OrganizationID   string    `json:"organization_id"`
	AllowedScopes    []string  `json:"allowed_scopes"`
	RateLimitPerHour int       `json:"rate_limit_per_hour"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	Name             string    `json:"name"`
	Description      string    `json:"description,omitempty"`
	RedirectURI      string    `json:"redirect_uri,omitempty"`
}

const clientColumns = `id, client_id, client_secret_hash, COALESCE(organization_id::text, ''),
	COALESCE(scopes, ARRAY[]::text[]), rate_limit_per_hour, status, created_at, name, description, redirect_uri, secret_version`

func scanClient(row rowScanner) (*Client, error) {
	var c Client
	err := row.Scan(&c.ID, &c.ClientID, &c.ClientSecretHash, &c.OrganizationID, &c.AllowedScopes,
		&c.RateLimitPerHour, &c.Status, &c.CreatedAt, &c.Name, &c.Description, &c.RedirectURI, &c.SecretVersion)
	return &c, err
}

func GetClientByID(id string) (*Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanClient(db.QueryRow(context.Background(), `SELECT `+clientColumns+` FROM api_clients WHERE client_id = $1`, id))
}

func CreateClient(c Client) (*Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanClient(db.QueryRow(context.Background(),
		`INSERT INTO api_clients (client_id, client_secret_hash, organization_id, scopes, name, description, redirect_uri)
		 SELECT $1, $2, id, $3, $4, $5, $6 FROM organizations WHERE id = $7 AND status = 'approved'
		 RETURNING `+clientColumns,
		c.ClientID, c.ClientSecretHash, c.AllowedScopes, c.Name, c.Description, c.RedirectURI, c.OrganizationID))
}

func RotateClientSecret(id, hash string) (*Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanClient(db.QueryRow(context.Background(),
		`UPDATE api_clients SET client_secret_hash = $2, secret_version = secret_version + 1
		 WHERE id::text = $1 OR client_id = $1 RETURNING `+clientColumns, id, hash))
}

func GetClients() ([]Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(context.Background(), `SELECT `+clientColumns+` FROM api_clients ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	clients := []Client{}
	for rows.Next() {
		client, err := scanClient(rows)
		if err != nil {
			return nil, err
		}
		clients = append(clients, *client)
	}
	return clients, rows.Err()
}
