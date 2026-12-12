package controllers

import (
	"depa-consent-backend/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func pageParams(c *gin.Context) (limit, offset int, requested, valid bool) {
	requested = c.Query("limit") != "" || c.Query("offset") != ""
	limit, limitErr := strconv.Atoi(c.DefaultQuery("limit", "30"))
	offset, offsetErr := strconv.Atoi(c.DefaultQuery("offset", "0"))
	valid = limitErr == nil && offsetErr == nil && limit >= 1 && limit <= 100 && offset >= 0 && offset <= 1000000
	if !valid {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose a page size from 1 to 100 and a valid offset")
	}
	return
}

func writePage[T any](c *gin.Context, rows []T, limit, offset int) {
	utils.SuccessResponse(c, gin.H{"items": rows[:min(limit, len(rows))], "more": len(rows) > limit, "offset": offset, "limit": limit})
}
