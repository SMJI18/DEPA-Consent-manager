package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateTemplate(c *gin.Context) {
	var req models.ConsentTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	req.CreatedBy = c.GetString("user_id")
	template, err := models.CreateConsentTemplate(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, template)
}

func GetTemplates(c *gin.Context) {
	templates, err := models.GetConsentTemplates()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, templates)
}

// -- Purposes CRUD
func CreatePurpose(c *gin.Context) {
	var req models.Purpose
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	p, err := models.CreatePurpose(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, p)
}

func GetPurposes(c *gin.Context) {
	ps, err := models.GetAllPurposes()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, ps)
}

func UpdatePurposeHandler(c *gin.Context) {
	var req models.Purpose
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	p, err := models.UpdatePurpose(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, p)
}

func DeletePurposeHandler(c *gin.Context) {
	id := c.Param("id")
	if err := models.DeletePurpose(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, gin.H{"deleted": id})
}

// -- Vendors CRUD
func CreateVendorHandler(c *gin.Context) {
	var req models.Vendor
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	v, err := models.CreateVendor(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, v)
}

func GetVendors(c *gin.Context) {
	vs, err := models.GetAllVendors()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, vs)
}

func UpdateVendorHandler(c *gin.Context) {
	var req models.Vendor
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	v, err := models.UpdateVendor(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, v)
}

func DeleteVendorHandler(c *gin.Context) {
	id := c.Param("id")
	if err := models.DeleteVendor(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, gin.H{"deleted": id})
}

// Update/Delete for templates
func UpdateTemplateHandler(c *gin.Context) {
	var req models.ConsentTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	t, err := models.UpdateConsentTemplate(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, t)
}

func DeleteTemplateHandler(c *gin.Context) {
	id := c.Param("id")
	if err := models.DeleteConsentTemplate(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	models.InvalidateCMPConfigCache()
	utils.SuccessResponse(c, gin.H{"deleted": id})
}

func CreateAsset(c *gin.Context) {
	var req models.Asset
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	if c.GetString("user_type") == "institution_admin" {
		req.OrgID = c.GetString("organization_id")
	}
	req.AssetKey = strings.TrimSpace(req.AssetKey)
	req.Description = strings.TrimSpace(req.Description)
	if _, err := uuid.Parse(req.OrgID); err != nil || req.AssetKey == "" || req.SensitivityLevel < 1 || req.SensitivityLevel > 3 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Organization, field key, and sensitivity (1–3) are required")
		return
	}
	if len(req.AssetKey) > 150 || len(req.Description) > 240 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Use up to 150 bytes for the field key and 240 for the description")
		return
	}
	asset, err := models.CreateAsset(req)
	if errors.Is(err, models.ErrDuplicateAsset) {
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Could not add the data field")
		return
	}
	utils.SuccessResponse(c, asset)
}

func GetAssets(c *gin.Context) {
	assets, err := models.GetAssets()
	writeAssets(c, assets, err)
}

func GetOrganizationAssets(c *gin.Context) {
	orgID := c.GetString("organization_id")
	if orgID == "" {
		utils.ErrorResponse(c, http.StatusForbidden, "An organization is required")
		return
	}
	assets, err := models.GetAssetsByOrg(orgID)
	writeAssets(c, assets, err)
}

func writeAssets(c *gin.Context, assets []models.Asset, err error) {
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load data fields")
		return
	}
	utils.SuccessResponse(c, assets)
}
