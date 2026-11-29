package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Vendor struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Domains   []string  `json:"domains"`
	Purposes  []string  `json:"purposes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func CreateVendor(v Vendor) (*Vendor, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	v.ID = uuid.NewString()
	now := time.Now().UTC()
	v.CreatedAt = now
	v.UpdatedAt = now

	domainsJSON, _ := json.Marshal(v.Domains)
	purposesJSON, _ := json.Marshal(v.Purposes)

	_, err = db.Exec(context.Background(), `INSERT INTO vendors (id, name, domains, purposes, created_at, updated_at) VALUES ($1,$2,$3::jsonb,$4::jsonb,$5,$6)`, v.ID, v.Name, string(domainsJSON), string(purposesJSON), v.CreatedAt, v.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func GetAllVendors() ([]Vendor, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(context.Background(), `SELECT id, name, domains, purposes, created_at, updated_at FROM vendors ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Vendor
	for rows.Next() {
		var v Vendor
		var domainsData string
		var purposesData string
		if err := rows.Scan(&v.ID, &v.Name, &domainsData, &purposesData, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(domainsData), &v.Domains)
		json.Unmarshal([]byte(purposesData), &v.Purposes)
		out = append(out, v)
	}
	return out, nil
}

func GetVendorByID(id string) (*Vendor, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	var v Vendor
	var domainsData string
	var purposesData string
	err = db.QueryRow(context.Background(), `SELECT id, name, domains, purposes, created_at, updated_at FROM vendors WHERE id=$1`, id).Scan(&v.ID, &v.Name, &domainsData, &purposesData, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(domainsData), &v.Domains)
	json.Unmarshal([]byte(purposesData), &v.Purposes)
	return &v, nil
}

func UpdateVendor(v Vendor) (*Vendor, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	domainsJSON, _ := json.Marshal(v.Domains)
	purposesJSON, _ := json.Marshal(v.Purposes)
	_, err = db.Exec(context.Background(), `UPDATE vendors SET name=$1, domains=$2::jsonb, purposes=$3::jsonb, updated_at=$4 WHERE id=$5`, v.Name, string(domainsJSON), string(purposesJSON), now, v.ID)
	if err != nil {
		return nil, err
	}
	v.UpdatedAt = now
	return &v, nil
}

func DeleteVendor(id string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(context.Background(), `DELETE FROM vendors WHERE id=$1`, id)
	return err
}
