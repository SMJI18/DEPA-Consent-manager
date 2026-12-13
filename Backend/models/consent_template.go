package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ConsentTemplate struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Attributes   []string  `json:"attributes"`
	DefaultScope string    `json:"default_scope"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

func CreateConsentTemplate(t ConsentTemplate) (*ConsentTemplate, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	t.ID = uuid.NewString()
	now := time.Now().UTC()
	t.CreatedAt = now
	attrsJSON, _ := json.Marshal(t.Attributes)
	_, err = db.Exec(context.Background(), `INSERT INTO consent_templates (id, name, description, default_scope, attributes, created_by, created_at) VALUES ($1,$2,$3,$4,$5::jsonb,$6,$7)`, t.ID, t.Name, t.Description, t.DefaultScope, string(attrsJSON), t.CreatedBy, t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func GetConsentTemplates() ([]ConsentTemplate, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(context.Background(), `SELECT id, name, COALESCE(description,''), COALESCE(default_scope,''), COALESCE(attributes,'[]'::jsonb), COALESCE(created_by::text,''), created_at FROM consent_templates ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConsentTemplate{}
	for rows.Next() {
		var t ConsentTemplate
		var attrsData string
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.DefaultScope, &attrsData, &t.CreatedBy, &t.CreatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(attrsData), &t.Attributes)
		out = append(out, t)
	}
	return out, rows.Err()
}

func UpdateConsentTemplate(t ConsentTemplate) (*ConsentTemplate, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	attrsJSON, _ := json.Marshal(t.Attributes)
	_, err = db.Exec(context.Background(), `UPDATE consent_templates SET name=$1, description=$2, default_scope=$3, attributes=$4::jsonb WHERE id=$5`, t.Name, t.Description, t.DefaultScope, string(attrsJSON), t.ID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func DeleteConsentTemplate(id string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(context.Background(), `DELETE FROM consent_templates WHERE id=$1`, id)
	return err
}
