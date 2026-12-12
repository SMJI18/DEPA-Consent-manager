package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetAdminDashboard returns admin dashboard data
func GetAdminDashboard(c *gin.Context) {
	// Get pending workflows
	pendingWorkflows, err := models.GetPendingWorkflows(10)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	// Get recent audit logs
	auditLogs, err := models.GetAuditLogs(10, 0, "", "")
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	summary, err := models.GetWorkflowSummary(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load system metrics")
		return
	}
	utils.SuccessResponse(c, gin.H{"summary": summary, "pending_workflows": pendingWorkflows, "recent_audit_logs": auditLogs})
}

// CreateWorkflow creates a new workflow
func CreateWorkflow(c *gin.Context) {
	var req models.Workflow
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.Type == "" || req.Title == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Type and title are required")
		return
	}

	req.InitiatorID = c.GetString("user_id")
	created, err := models.CreateWorkflow(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// GetWorkflows retrieves workflows with filtering
func GetWorkflows(c *gin.Context) {
	assigneeID := c.Query("assignee_id")
	stateParam := c.Query("state")

	var states []models.WorkflowState
	if stateParam != "" {
		states = append(states, models.WorkflowState(stateParam))
	}

	if assigneeID == "" {
		// Get pending workflows if no assignee specified
		workflows, err := models.GetPendingWorkflows(50)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
			return
		}

		utils.SuccessResponse(c, map[string]interface{}{
			"workflows": workflows,
			"count":     len(workflows),
		})
		return
	}

	workflows, err := models.GetWorkflowsByAssignee(assigneeID, states)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"workflows": workflows,
		"count":     len(workflows),
	})
}

// UpdateWorkflowState updates the state of a workflow
func UpdateWorkflowState(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Workflow ID is required")
		return
	}

	var req struct {
		State      models.WorkflowState `json:"state" binding:"required"`
		AssigneeID *string              `json:"assignee_id"`
		Comment    string               `json:"comment"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	err := models.UpdateWorkflowState(id, req.State, req.AssigneeID, req.Comment)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Workflow state updated successfully",
	})
}

// CreateBulkOperation creates a new bulk operation
func CreateBulkOperation(c *gin.Context) {
	var req models.BulkOperation
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	if req.EntityType != "organization" || (req.Type != "approve" && req.Type != "reject") || len(req.EntityIDs) == 0 || len(req.EntityIDs) > 100 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Select up to 100 institutions for approval or rejection")
		return
	}
	req.InitiatorID = c.GetString("user_id")
	req.Status, req.Progress, req.Results = "pending", 0, nil
	created, err := models.CreateBulkOperation(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	// Start processing the bulk operation asynchronously
	go processBulkOperation(*created)

	utils.SuccessResponse(c, created)
}

// processBulkOperation processes a bulk operation asynchronously
func processBulkOperation(operation models.BulkOperation) {
	total := len(operation.EntityIDs)
	processed := 0
	results := make(map[string]interface{})

	for _, entityID := range operation.EntityIDs {
		// Process each entity based on operation type
		switch operation.Type {
		case "approve":
			err := processBulkApproval(operation.EntityType, entityID, operation.Parameters)
			if err != nil {
				results[entityID] = map[string]interface{}{
					"status": "failed",
					"error":  "Organization could not be updated",
				}
			} else {
				results[entityID] = map[string]interface{}{
					"status": "success",
				}
			}
		case "reject":
			err := processBulkRejection(operation.EntityType, entityID, operation.Parameters)
			if err != nil {
				results[entityID] = map[string]interface{}{
					"status": "failed",
					"error":  "Organization could not be updated",
				}
			} else {
				results[entityID] = map[string]interface{}{
					"status": "success",
				}
			}
		default:
			results[entityID] = map[string]interface{}{
				"status": "failed",
				"error":  "Unknown operation type",
			}
		}

		processed++
		progress := (processed * 100) / total

		// Update progress
		models.UpdateBulkOperationProgress(operation.ID, progress, results)
	}
}

// processBulkApproval processes bulk approval for different entity types
func processBulkApproval(entityType, entityID string, parameters map[string]interface{}) error {
	if entityType != "organization" {
		return fmt.Errorf("bulk approval supports institution applications")
	}
	note, _ := parameters["note"].(string)
	_, err := models.UpdateOrganizationStatus(entityID, "approved", note)
	return err
}

func processBulkRejection(entityType, entityID string, parameters map[string]interface{}) error {
	if entityType != "organization" {
		return fmt.Errorf("bulk rejection supports institution applications")
	}
	note, _ := parameters["note"].(string)
	_, err := models.UpdateOrganizationStatus(entityID, "rejected", note)
	return err
}

func GetBulkOperations(c *gin.Context) {
	operations, err := models.ListBulkOperations(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load bulk operations")
		return
	}
	utils.SuccessResponse(c, gin.H{"operations": operations, "count": len(operations)})
}

// EscalateWorkflows manually triggers workflow escalation
func EscalateWorkflows(c *gin.Context) {
	err := models.EscalateOverdueWorkflows()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Workflow escalation completed",
	})
}

// GetComplianceReport generates a compliance report
func GetComplianceReport(c *gin.Context) {
	utils.ErrorResponse(c, http.StatusNotImplemented, "An independent compliance assessment is required")
}

func GetSystemHealth(c *gin.Context) {
	if err := models.CheckDatabase(c.Request.Context()); err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Database is unavailable")
		return
	}
	utils.SuccessResponse(c, gin.H{"status": "healthy", "database": "ready", "timestamp": time.Now().UTC()})
}

// ExportData exports data in various formats
func ExportData(c *gin.Context) {
	exportType := c.Query("type")
	format := c.DefaultQuery("format", "json")

	if exportType == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Export type is required")
		return
	}

	// Generate export based on type and format
	switch exportType {
	case "audit_logs":
		// Export audit logs
		logs, err := models.GetAuditLogs(1000, 0, "", "")
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
			return
		}

		if format == "csv" {
			c.Header("Content-Type", "text/csv")
			c.Header("Content-Disposition", "attachment; filename=audit_logs.csv")
			writer := csv.NewWriter(c.Writer)
			_ = writer.Write([]string{"ID", "Actor", "Action", "Created At"})
			for _, entry := range logs {
				_ = writer.Write([]string{entry.ID, entry.Actor, entry.Action, entry.CreatedAt.Format(time.RFC3339)})
			}
			writer.Flush()
		} else {
			utils.SuccessResponse(c, map[string]interface{}{
				"export_type": exportType,
				"format":      format,
				"data":        logs,
				"count":       len(logs),
			})
		}

	case "consents":
		utils.ErrorResponse(c, http.StatusNotImplemented, "Platform-wide consent export is unavailable")

	default:
		utils.ErrorResponse(c, http.StatusBadRequest, "Unknown export type")
	}
}
