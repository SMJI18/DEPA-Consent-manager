package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateHealthcareProvider creates a new healthcare provider
func CreateHealthcareProvider(c *gin.Context) {
	var req models.HealthcareProvider
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.OrganizationID == "" || req.ProviderType == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Organization ID and provider type are required")
		return
	}

	created, err := models.CreateHealthcareProvider(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// CreateEducationProvider creates a new education provider
func CreateEducationProvider(c *gin.Context) {
	var req models.EducationProvider
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.OrganizationID == "" || req.InstitutionType == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Organization ID and institution type are required")
		return
	}

	created, err := models.CreateEducationProvider(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// CreateHealthcareConsent creates a healthcare-specific consent
func CreateHealthcareConsent(c *gin.Context) {
	var req models.HealthcareConsent
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.UserID == "" || req.ProviderID == "" || req.ConsentType == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "User ID, provider ID, and consent type are required")
		return
	}

	created, err := models.CreateHealthcareConsent(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// CreateEducationConsent creates an education-specific consent
func CreateEducationConsent(c *gin.Context) {
	var req models.EducationConsent
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.UserID == "" || req.InstitutionID == "" || req.ConsentType == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "User ID, institution ID, and consent type are required")
		return
	}

	created, err := models.CreateEducationConsent(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// GetHealthcareConsents retrieves healthcare consents for a provider
func GetHealthcareConsents(c *gin.Context) {
	providerID := c.Query("provider_id")
	if providerID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Provider ID is required")
		return
	}

	consents, err := models.GetHealthcareConsentsByProvider(providerID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"consents": consents,
		"count":    len(consents),
	})
}

// GetEducationConsents retrieves education consents for an institution
func GetEducationConsents(c *gin.Context) {
	institutionID := c.Query("institution_id")
	if institutionID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Institution ID is required")
		return
	}

	consents, err := models.GetEducationConsentsByInstitution(institutionID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"consents": consents,
		"count":    len(consents),
	})
}

// GetFHIRConsent converts and returns a healthcare consent in FHIR format
func GetFHIRConsent(c *gin.Context) {
	consentID := c.Param("id")
	if consentID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Consent ID is required")
		return
	}

	consent, err := models.GetHealthcareConsentByID(consentID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Healthcare consent not found")
		return
	}
	utils.SuccessResponse(c, consent.ConvertToFHIRConsent())
}

// ValidateHIPAACompliance validates HIPAA compliance for healthcare consent
func ValidateHIPAACompliance(c *gin.Context) {
	utils.ErrorResponse(c, http.StatusNotImplemented, "An independent HIPAA assessment is required")
}

func ValidateFERPACompliance(c *gin.Context) {
	utils.ErrorResponse(c, http.StatusNotImplemented, "An independent FERPA assessment is required")
}

// GetHealthcareDataCategories returns standard healthcare data categories
func GetHealthcareDataCategories(c *gin.Context) {
	categories := map[string]interface{}{
		"categories": []map[string]interface{}{
			{
				"code":        "demographics",
				"display":     "Demographics",
				"description": "Basic demographic information",
				"sensitivity": "low",
			},
			{
				"code":        "clinical",
				"display":     "Clinical Data",
				"description": "Medical records, diagnoses, treatments",
				"sensitivity": "high",
			},
			{
				"code":        "genetic",
				"display":     "Genetic Information",
				"description": "Genetic test results and family history",
				"sensitivity": "very_high",
			},
			{
				"code":        "imaging",
				"display":     "Medical Imaging",
				"description": "X-rays, MRIs, CT scans",
				"sensitivity": "high",
			},
			{
				"code":        "behavioral",
				"display":     "Behavioral Health",
				"description": "Mental health and substance abuse records",
				"sensitivity": "very_high",
			},
		},
	}

	utils.SuccessResponse(c, categories)
}

// GetEducationDataCategories returns standard education data categories
func GetEducationDataCategories(c *gin.Context) {
	categories := map[string]interface{}{
		"categories": []map[string]interface{}{
			{
				"code":        "academic",
				"display":     "Academic Records",
				"description": "Grades, transcripts, course history",
				"sensitivity": "medium",
			},
			{
				"code":        "behavioral",
				"display":     "Behavioral Data",
				"description": "Disciplinary records, attendance",
				"sensitivity": "medium",
			},
			{
				"code":        "demographic",
				"display":     "Demographics",
				"description": "Basic student information",
				"sensitivity": "low",
			},
			{
				"code":        "assessment",
				"display":     "Assessment Data",
				"description": "Test scores, evaluations",
				"sensitivity": "medium",
			},
			{
				"code":        "financial",
				"display":     "Financial Information",
				"description": "Financial aid, payment records",
				"sensitivity": "high",
			},
		},
	}

	utils.SuccessResponse(c, categories)
}
