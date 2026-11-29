package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkflowState represents the state of a workflow
type WorkflowState string

const (
	WorkflowStatePending    WorkflowState = "pending"
	WorkflowStateInProgress WorkflowState = "in_progress"
	WorkflowStateApproved   WorkflowState = "approved"
	WorkflowStateRejected   WorkflowState = "rejected"
	WorkflowStateEscalated  WorkflowState = "escalated"
	WorkflowStateExpired    WorkflowState = "expired"
)

// WorkflowType represents different types of workflows
type WorkflowType string

const (
	WorkflowTypeOrganizationApproval WorkflowType = "organization_approval"
	WorkflowTypeConsentRequest       WorkflowType = "consent_request"
	WorkflowTypeDataAccess           WorkflowType = "data_access"
	WorkflowTypeComplianceReview     WorkflowType = "compliance_review"
	WorkflowTypeIncidentResponse     WorkflowType = "incident_response"
)

// Workflow represents a business workflow
type Workflow struct {
	ID             string                 `json:"id"`
	Type           WorkflowType           `json:"type"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description"`
	InitiatorID    string                 `json:"initiator_id"`
	InitiatorType  string                 `json:"initiator_type"` // user, system, client
	AssigneeID     *string                `json:"assignee_id"`
	State          WorkflowState          `json:"state"`
	Priority       string                 `json:"priority"` // low, medium, high, critical
	DueDate        *time.Time             `json:"due_date"`
	EscalationDate *time.Time             `json:"escalation_date"`
	Data           map[string]interface{} `json:"data"`
	Steps          []WorkflowStep         `json:"steps"`
	Comments       []WorkflowComment      `json:"comments"`
	Tags           []string               `json:"tags"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	CompletedAt    *time.Time             `json:"completed_at"`
}

// WorkflowStep represents a step in a workflow
type WorkflowStep struct {
	ID          string                 `json:"id"`
	WorkflowID  string                 `json:"workflow_id"`
	StepNumber  int                    `json:"step_number"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	AssigneeID  *string                `json:"assignee_id"`
	State       WorkflowState          `json:"state"`
	Action      string                 `json:"action"` // approve, reject, review, escalate
	Data        map[string]interface{} `json:"data"`
	DueDate     *time.Time             `json:"due_date"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CompletedAt *time.Time             `json:"completed_at"`
}

// WorkflowComment represents a comment on a workflow
type WorkflowComment struct {
	ID         string    `json:"id"`
	WorkflowID string    `json:"workflow_id"`
	AuthorID   string    `json:"author_id"`
	AuthorType string    `json:"author_type"` // user, system
	Content    string    `json:"content"`
	IsInternal bool      `json:"is_internal"`
	CreatedAt  time.Time `json:"created_at"`
}

// WorkflowTemplate represents a reusable workflow template
type WorkflowTemplate struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        WorkflowType           `json:"type"`
	Description string                 `json:"description"`
	Steps       []WorkflowStepTemplate `json:"steps"`
	Settings    map[string]interface{} `json:"settings"`
	IsActive    bool                   `json:"is_active"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// WorkflowStepTemplate represents a step template
type WorkflowStepTemplate struct {
	StepNumber   int                    `json:"step_number"`
	Title        string                 `json:"title"`
	Description  string                 `json:"description"`
	Action       string                 `json:"action"`
	AssigneeRole string                 `json:"assignee_role"` // admin, compliance_officer, data_officer
	DueDays      *int                   `json:"due_days"`
	Settings     map[string]interface{} `json:"settings"`
}

// BulkOperation represents a bulk operation on multiple items
type BulkOperation struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`        // approve, reject, delete, update
	EntityType  string                 `json:"entity_type"` // consent_request, organization, user
	EntityIDs   []string               `json:"entity_ids"`
	Parameters  map[string]interface{} `json:"parameters"`
	InitiatorID string                 `json:"initiator_id"`
	Status      string                 `json:"status"`   // pending, in_progress, completed, failed
	Progress    int                    `json:"progress"` // 0-100
	Results     map[string]interface{} `json:"results"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CompletedAt *time.Time             `json:"completed_at"`
}

// CreateWorkflow creates a new workflow
func CreateWorkflow(w Workflow) (*Workflow, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	w.ID = uuid.NewString()
	now := time.Now().UTC()
	w.CreatedAt = now
	w.UpdatedAt = now

	if w.State == "" {
		w.State = WorkflowStatePending
	}

	dataJSON, _ := json.Marshal(w.Data)
	tagsJSON, _ := json.Marshal(w.Tags)

	_, err = db.Exec(context.Background(),
		`INSERT INTO workflows (id, type, title, description, initiator_id, initiator_type,
		                       assignee_id, state, priority, due_date, escalation_date,
		                       data, tags, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb, $13::jsonb, $14, $15)`,
		w.ID, w.Type, w.Title, w.Description, w.InitiatorID, w.InitiatorType,
		w.AssigneeID, w.State, w.Priority, w.DueDate, w.EscalationDate,
		string(dataJSON), string(tagsJSON), w.CreatedAt, w.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &w, nil
}

// UpdateWorkflowState updates the state of a workflow
func UpdateWorkflowState(id string, state WorkflowState, assigneeID *string, comment string) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	// Update workflow state
	_, err = db.Exec(context.Background(),
		`UPDATE workflows SET state = $1, assignee_id = $2, updated_at = $3 WHERE id = $4`,
		state, assigneeID, now, id)
	if err != nil {
		return err
	}

	// Add comment if provided
	if comment != "" {
		commentID := uuid.NewString()
		_, err = db.Exec(context.Background(),
			`INSERT INTO workflow_comments (id, workflow_id, author_id, author_type, content, is_internal, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			commentID, id, "system", "system", comment, false, now)
	}

	return err
}

// GetWorkflowsByAssignee retrieves workflows assigned to a user
func GetWorkflowsByAssignee(assigneeID string, states []WorkflowState) ([]Workflow, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	query := `SELECT id, type, title, description, initiator_id, initiator_type,
	                 assignee_id, state, priority, due_date, escalation_date,
	                 data, tags, created_at, updated_at, completed_at
	          FROM workflows WHERE assignee_id = $1`

	args := []interface{}{assigneeID}

	if len(states) > 0 {
		query += ` AND state = ANY($2)`
		stateStrings := make([]string, len(states))
		for i, state := range states {
			stateStrings[i] = string(state)
		}
		args = append(args, stateStrings)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := db.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workflows []Workflow
	for rows.Next() {
		var w Workflow
		var dataJSON, tagsJSON string

		err := rows.Scan(&w.ID, &w.Type, &w.Title, &w.Description, &w.InitiatorID,
			&w.InitiatorType, &w.AssigneeID, &w.State, &w.Priority, &w.DueDate,
			&w.EscalationDate, &dataJSON, &tagsJSON, &w.CreatedAt, &w.UpdatedAt, &w.CompletedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(dataJSON), &w.Data)
		json.Unmarshal([]byte(tagsJSON), &w.Tags)

		workflows = append(workflows, w)
	}

	return workflows, nil
}

// CreateBulkOperation creates a new bulk operation
func CreateBulkOperation(bo BulkOperation) (*BulkOperation, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	bo.ID = uuid.NewString()
	now := time.Now().UTC()
	bo.CreatedAt = now
	bo.UpdatedAt = now

	if bo.Status == "" {
		bo.Status = "pending"
	}

	entityIDsJSON, _ := json.Marshal(bo.EntityIDs)
	parametersJSON, _ := json.Marshal(bo.Parameters)
	resultsJSON, _ := json.Marshal(bo.Results)

	_, err = db.Exec(context.Background(),
		`INSERT INTO bulk_operations (id, type, entity_type, entity_ids, parameters,
		                             initiator_id, status, progress, results, created_at, updated_at)
		 VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6, $7, $8, $9::jsonb, $10, $11)`,
		bo.ID, bo.Type, bo.EntityType, string(entityIDsJSON), string(parametersJSON),
		bo.InitiatorID, bo.Status, bo.Progress, string(resultsJSON), bo.CreatedAt, bo.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &bo, nil
}

// UpdateBulkOperationProgress updates the progress of a bulk operation
func UpdateBulkOperationProgress(id string, progress int, results map[string]interface{}) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	resultsJSON, _ := json.Marshal(results)

	status := "in_progress"
	var completedAt *time.Time
	if progress >= 100 {
		status = "completed"
		completedAt = &now
	}

	_, err = db.Exec(context.Background(),
		`UPDATE bulk_operations SET progress = $1, results = $2::jsonb, status = $3, 
		                           updated_at = $4, completed_at = $5 WHERE id = $6`,
		progress, string(resultsJSON), status, now, completedAt, id)

	return err
}

// GetPendingWorkflows retrieves workflows that need attention
func GetPendingWorkflows(limit int) ([]Workflow, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, type, title, description, initiator_id, initiator_type,
		        assignee_id, state, priority, due_date, escalation_date,
		        data, tags, created_at, updated_at, completed_at
		 FROM workflows 
		 WHERE state IN ('pending', 'in_progress') 
		 ORDER BY 
		   CASE priority 
		     WHEN 'critical' THEN 1 
		     WHEN 'high' THEN 2 
		     WHEN 'medium' THEN 3 
		     ELSE 4 
		   END,
		   created_at ASC
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workflows []Workflow
	for rows.Next() {
		var w Workflow
		var dataJSON, tagsJSON string

		err := rows.Scan(&w.ID, &w.Type, &w.Title, &w.Description, &w.InitiatorID,
			&w.InitiatorType, &w.AssigneeID, &w.State, &w.Priority, &w.DueDate,
			&w.EscalationDate, &dataJSON, &tagsJSON, &w.CreatedAt, &w.UpdatedAt, &w.CompletedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(dataJSON), &w.Data)
		json.Unmarshal([]byte(tagsJSON), &w.Tags)

		workflows = append(workflows, w)
	}

	return workflows, nil
}

// EscalateOverdueWorkflows escalates workflows that are past their escalation date
func EscalateOverdueWorkflows() error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	_, err = db.Exec(context.Background(),
		`UPDATE workflows 
		 SET state = 'escalated', updated_at = $1 
		 WHERE state IN ('pending', 'in_progress') 
		   AND escalation_date IS NOT NULL 
		   AND escalation_date < $1`,
		now)

	return err
}
func GetWorkflowSummary(ctx context.Context) (map[string]int, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	var workflows, grants, requests int
	err = db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM workflows WHERE state = 'pending'),
		(SELECT count(*) FROM consent_artifacts WHERE status = 'active' AND
		  (valid_to IS NULL OR valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC')),
		(SELECT count(*) FROM consent_requests WHERE status = 'pending' AND
		  (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP AT TIME ZONE 'UTC'))`).Scan(&workflows, &grants, &requests)
	return map[string]int{"pending_workflows": workflows, "active_grants": grants, "pending_requests": requests}, err
}

func ListBulkOperations(ctx context.Context) ([]BulkOperation, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id, type, entity_type, entity_ids, parameters, initiator_id,
		status, progress, results, created_at, updated_at, completed_at FROM bulk_operations ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	operations := []BulkOperation{}
	for rows.Next() {
		var item BulkOperation
		if err := rows.Scan(&item.ID, &item.Type, &item.EntityType, &item.EntityIDs, &item.Parameters,
			&item.InitiatorID, &item.Status, &item.Progress, &item.Results, &item.CreatedAt, &item.UpdatedAt, &item.CompletedAt); err != nil {
			return nil, err
		}
		operations = append(operations, item)
	}
	return operations, rows.Err()
}
