package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"encoding/base64"
	"encoding/csv"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func actorFor(c *gin.Context) models.AuditActor {
	actor := models.AuditActor{ID: c.GetString("user_id"), Kind: "user", Role: c.GetString("user_type"),
		OrganizationID: c.GetString("organization_id"), RequestID: c.GetString("request_id")}
	if clientID := c.GetString("client_id"); clientID != "" {
		actor.ID, actor.Kind, actor.Role = clientID, "client", "verify_consent"
	}
	return actor
}

func GetAuditLogs(c *gin.Context) {
	limit, offset, _, valid := pageParams(c)
	if !valid {
		return
	}
	before, beforeID := time.Time{}, ""
	if cursor := c.Query("before"); cursor != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(cursor)
		timestamp, id, found := strings.Cut(string(decoded), "|")
		parsed, timeErr := time.Parse(time.RFC3339Nano, timestamp)
		if len(cursor) > 128 || err != nil || !found || timeErr != nil || uuid.Validate(id) != nil || offset != 0 {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid activity cursor")
			return
		}
		before, beforeID = parsed, id
	}
	actor, org, subject := "", "", ""
	switch c.GetString("user_type") {
	case "system_admin":
		actor = c.Query("actor")
	case "institution_admin":
		org = c.GetString("organization_id")
		if org == "" {
			utils.ErrorResponse(c, http.StatusForbidden, "An institution is required")
			return
		}
	case "end_user":
		subject = c.GetString("user_id")
	default:
		utils.ErrorResponse(c, http.StatusForbidden, "Activity is unavailable")
		return
	}
	logs, err := models.ListAuditLogsBefore(c.Request.Context(), limit+1, offset, actor, c.Query("action"), org, subject, before, beforeID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load activity")
		return
	}
	next := ""
	if len(logs) > limit {
		logs = logs[:limit]
		last := logs[len(logs)-1]
		next = base64.RawURLEncoding.EncodeToString([]byte(last.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + last.ID))
	}
	if c.Query("format") == "csv" {
		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=activity.csv")
		writer := csv.NewWriter(c.Writer)
		_ = writer.Write([]string{"ID", "Actor", "Action", "Decision", "Date"})
		for _, entry := range logs {
			decision, _ := entry.Details["decision"].(string)
			_ = writer.Write([]string{entry.ID, entry.Actor, entry.Action, decision, entry.CreatedAt.UTC().Format(time.RFC3339)})
		}
		writer.Flush()
		return
	}
	utils.SuccessResponse(c, gin.H{"logs": logs, "count": len(logs), "limit": limit, "offset": offset, "next_cursor": next})
}

func VerifyAuditChain(c *gin.Context) {
	result, err := models.InspectAuditChain(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not verify the audit log")
		return
	}
	utils.SuccessResponse(c, result)
}
