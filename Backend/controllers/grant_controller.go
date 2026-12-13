package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func GrantState(operation string, wholeRequest bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if uuid.Validate(id) != nil {
			utils.ErrorResponse(c, http.StatusNotFound, "Grant not found")
			return
		}
		count, err := models.ChangeGrantState(c.Request.Context(), id, wholeRequest, operation, actorFor(c))
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			utils.ErrorResponse(c, http.StatusNotFound, "Grant not found")
		case errors.Is(err, models.ErrGrantTransition):
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
		case err != nil:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Could not update access")
		default:
			utils.SuccessResponse(c, gin.H{"updated": count})
		}
	}
}

func ConsentReceipt(c *gin.Context) {
	id := c.Param("id")
	if uuid.Validate(id) != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Receipt not found")
		return
	}
	receipt, err := models.GetConsentReceipt(c.Request.Context(), id, actorFor(c))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		utils.ErrorResponse(c, http.StatusNotFound, "Receipt not found")
	case err != nil:
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load receipt")
	default:
		utils.SuccessResponse(c, receipt)
	}
}

func Inbox(c *gin.Context) {
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := c.Query("filter")
	if err != nil || offset < 0 || (filter != "" && filter != "read" && filter != "unread") {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid notification filter or offset")
		return
	}
	items, unread, err := models.GetInbox(c.Request.Context(), c.GetString("user_id"), offset, filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load notifications")
		return
	}
	utils.SuccessResponse(c, gin.H{"items": items, "unread": unread})
}

func MarkInboxRead(c *gin.Context) {
	if err := models.MarkInboxRead(c.Request.Context(), c.GetString("user_id")); err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not update notifications")
		return
	}
	c.Status(http.StatusNoContent)
}

func SetInboxRead(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		Read *bool `json:"read" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || uuid.Validate(id) != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid notification update")
		return
	}
	err := models.SetInboxRead(c.Request.Context(), c.GetString("user_id"), id, *body.Read)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		utils.ErrorResponse(c, http.StatusNotFound, "Notification not found")
	case err != nil:
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not update notification")
	default:
		c.Status(http.StatusNoContent)
	}
}
