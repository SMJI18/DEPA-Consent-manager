package models

import (
	"context"
	"time"
)

type Organization struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone"`
	Status       string    `json:"status"`
	ReviewNote   string    `json:"review_note"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrganizationSignupInput struct {
	Name              string
	ContactEmail      string
	ContactPhone      string
	AdminFullName     string
	AdminEmail        string
	AdminPhone        string
	AdminPasswordHash string
}

func scanOrganization(row rowScanner) (*Organization, error) {
	var org Organization
	if err := row.Scan(
		&org.ID,
		&org.Name,
		&org.ContactEmail,
		&org.ContactPhone,
		&org.Status,
		&org.ReviewNote,
		&org.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &org, nil
}

func CreateOrganizationSignup(input OrganizationSignupInput) (*Organization, *User, error) {
	db, err := getDB()
	if err != nil {
		return nil, nil, err
	}

	ctx := context.Background()
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	org, err := scanOrganization(tx.QueryRow(
		ctx,
		`INSERT INTO organizations (name, contact_email, contact_phone, status)
		 VALUES ($1, $2, $3, 'pending')
		 RETURNING id, name, contact_email, contact_phone, status, COALESCE(review_note, ''), created_at`,
		input.Name,
		input.ContactEmail,
		input.ContactPhone,
	))
	if err != nil {
		return nil, nil, err
	}

	admin, err := scanUser(tx.QueryRow(
		ctx,
		`INSERT INTO users (email, phone, full_name, user_type, status, password_hash, organization_id)
		 VALUES ($1, $2, $3, 'admin', 'pending', $4, $5)
		 RETURNING id, email, phone, full_name, user_type, status, password_hash, organization_id, created_at`,
		input.AdminEmail,
		input.AdminPhone,
		input.AdminFullName,
		input.AdminPasswordHash,
		org.ID,
	))
	if err != nil {
		return nil, nil, err
	}
	actor := AuditActor{ID: admin.ID, Kind: "user", Role: "institution_admin", OrganizationID: org.ID}
	if err := actor.append(ctx, tx, "account_institution_applied", "account", admin.ID, nil); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return org, admin, nil
}

func GetOrganizationsByStatus(status string) ([]Organization, error) {
	return OrganizationPage(context.Background(), status, 0, 0)
}

func OrganizationPage(ctx context.Context, status string, limit, offset int) ([]Organization, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(
		ctx,
		`SELECT id, name, contact_email, contact_phone, status, COALESCE(review_note, ''), created_at
		 FROM organizations
		 WHERE status = $1
		 ORDER BY created_at ASC,id ASC LIMIT NULLIF($2,0) OFFSET $3`,
		status, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orgs := []Organization{}
	for rows.Next() {
		org, err := scanOrganization(rows)
		if err != nil {
			return nil, err
		}
		orgs = append(orgs, *org)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orgs, nil
}

func UpdateOrganizationStatus(id, status, note string) (*Organization, error) {
	return ReviewOrganization(context.Background(), id, status, note, AuditActor{Kind: "system", Role: "system_admin"})
}

func SetOrganizationAvailability(ctx context.Context, id string, suspended bool, actor AuditActor) (*Organization, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	from, to, action := "suspended", "approved", "organization_resumed"
	if suspended {
		from, to, action = "approved", "suspended", "organization_suspended"
	}
	org, err := scanOrganization(tx.QueryRow(ctx, `UPDATE organizations SET status=$3 WHERE id=$1 AND status=$2
		RETURNING id,name,contact_email,contact_phone,status,COALESCE(review_note,''),created_at`, id, from, to))
	if err != nil {
		return nil, err
	}
	if suspended {
		if _, err := tx.Exec(ctx, `DELETE FROM user_sessions s USING users u WHERE u.id=s.user_id AND u.organization_id=$1`, id); err != nil {
			return nil, err
		}
	}
	actor.OrganizationID = id
	if err := actor.append(ctx, tx, action, "organization", id, nil); err != nil {
		return nil, err
	}
	return org, tx.Commit(ctx)
}

func ReviewOrganization(ctx context.Context, id, status, note string, actor AuditActor) (*Organization, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	org, err := scanOrganization(tx.QueryRow(
		ctx,
		`UPDATE organizations
		 SET status = $1,
		     review_note = NULLIF($2, '')
		 WHERE id = $3 AND status = 'pending'
		 RETURNING id, name, contact_email, contact_phone, status, COALESCE(review_note, ''), created_at`,
		status,
		note,
		id,
	))
	if err != nil {
		return nil, err
	}

	userStatus := "pending"
	switch status {
	case "approved":
		userStatus = "active"
	case "rejected":
		userStatus = "rejected"
	default:
		userStatus = status
	}

	if _, err := tx.Exec(
		ctx,
		`UPDATE users
		 SET status = $1
		 WHERE organization_id = $2 AND user_type = 'admin'`,
		userStatus,
		id,
	); err != nil {
		return nil, err
	}

	actor.OrganizationID = id
	actor.OrganizationID = id
	if err := actor.append(ctx, tx, "organization_"+status, "organization", id, nil); err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO notifications (type,recipient_id,recipient_type,title,message,data,status,deduplication_key)
		SELECT 'in_app',id,'user',$2,'Your institution application has been reviewed.',
		jsonb_build_object('kind','institution','id',$1::text),'delivered',$3
		FROM users WHERE organization_id = $1::uuid AND user_type IN ('admin','institution_admin')
		ON CONFLICT (recipient_id,deduplication_key) DO NOTHING`, id, "Institution "+status, "organization:"+id+":"+status)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return org, nil
}
