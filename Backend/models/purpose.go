package models

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Purpose struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TCFID       int       `json:"tcf_id"` // optional mapping to IAB TCF purpose id
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func CreatePurpose(p Purpose) (*Purpose, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	p.ID = uuid.NewString()
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	_, err = db.Exec(context.Background(), `INSERT INTO purposes (id, name, description, tcf_id, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6)`, p.ID, p.Name, p.Description, p.TCFID, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func GetAllPurposes() ([]Purpose, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(context.Background(), `SELECT id, name, description, tcf_id, created_at, updated_at FROM purposes ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Purpose
	for rows.Next() {
		var p Purpose
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.TCFID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func GetPurposeByID(id string) (*Purpose, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	var p Purpose
	err = db.QueryRow(context.Background(), `SELECT id, name, description, tcf_id, created_at, updated_at FROM purposes WHERE id=$1`, id).Scan(&p.ID, &p.Name, &p.Description, &p.TCFID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func UpdatePurpose(p Purpose) (*Purpose, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	_, err = db.Exec(context.Background(), `UPDATE purposes SET name=$1, description=$2, tcf_id=$3, updated_at=$4 WHERE id=$5`, p.Name, p.Description, p.TCFID, now, p.ID)
	if err != nil {
		return nil, err
	}
	p.UpdatedAt = now
	return &p, nil
}

func DeletePurpose(id string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(context.Background(), `DELETE FROM purposes WHERE id=$1`, id)
	return err
}
