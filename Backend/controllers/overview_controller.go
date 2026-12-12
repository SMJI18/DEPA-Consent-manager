package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SystemOverview(c *gin.Context) {
	summary, err := models.OperationsOverview(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load system overview")
		return
	}
	utils.SuccessResponse(c, summary)
}
