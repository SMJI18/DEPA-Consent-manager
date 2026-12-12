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

func GetClientByID(ctx context.Context, id string) (*Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanClient(db.QueryRow(ctx, `SELECT `+clientColumns+` FROM api_clients WHERE client_id = $1`, id))
}

func ClientOrganizationIsActive(ctx context.Context, orgID string) (bool, error) {
	if orgID == "" {
		return false, nil
	}
	db, err := getDB()
	if err != nil {
		return false, err
	}
	var active bool
	err = db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM organizations WHERE id=$1 AND status='approved')`, orgID).Scan(&active)
	return active, err
}

func CreateClient(ctx context.Context, c Client, actor AuditActor) (*Client, error) {
	return changeClient(ctx, actor, "client_registered", `INSERT INTO api_clients
		(client_id,client_secret_hash,organization_id,scopes,name,description,redirect_uri)
		SELECT $1,$2,id,$3,$4,$5,$6 FROM organizations WHERE id = $7 AND status = 'approved'
		RETURNING `+clientColumns, c.ClientID, c.ClientSecretHash, c.AllowedScopes, c.Name, c.Description, c.RedirectURI, c.OrganizationID)
}

func RotateClientSecret(ctx context.Context, id, hash string, actor AuditActor) (*Client, error) {
	return changeClient(ctx, actor, "client_secret_rotated", `UPDATE api_clients SET client_secret_hash = $2,secret_version = secret_version + 1
		WHERE (id::text = $1 OR client_id = $1) AND status IN ('active','suspended') RETURNING `+clientColumns, id, hash)
}

func SetClientStatus(ctx context.Context, id, status string, actor AuditActor) (*Client, error) {
	return changeClient(ctx, actor, "client_status_changed", `UPDATE api_clients SET status = $2,secret_version = secret_version + 1
		WHERE (id::text = $1 OR client_id = $1) AND status <> 'revoked' AND status <> $2 RETURNING `+clientColumns, id, status)
}

func changeClient(ctx context.Context, actor AuditActor, action, query string, args ...interface{}) (*Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	client, err := scanClient(tx.QueryRow(ctx, query, args...))
	if err != nil {
		return nil, err
	}
	actor.OrganizationID = client.OrganizationID
	if err = actor.append(ctx, tx, action, "api_client", client.ID, map[string]interface{}{
		"client_id": client.ClientID, "status": client.Status, "scopes": client.AllowedScopes,
	}); err != nil {
		return nil, err
	}
	return client, tx.Commit(ctx)
}

func GetClients() ([]Client, error) {
	return ClientsPage(context.Background(), "", 0, 0)
}

func ClientsPage(ctx context.Context, status string, limit, offset int) ([]Client, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT `+clientColumns+` FROM api_clients WHERE ($1='' OR status=$1)
		ORDER BY created_at DESC,id DESC LIMIT NULLIF($2,0) OFFSET $3`, status, limit, offset)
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
