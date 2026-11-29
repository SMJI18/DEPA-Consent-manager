package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// HealthcareProvider represents a healthcare organization
type HealthcareProvider struct {
	ID              string    `json:"id"`
	OrganizationID  string    `json:"organization_id"`
	ProviderType    string    `json:"provider_type"` // hospital, clinic, lab, pharmacy
	NPI             string    `json:"npi"`           // National Provider Identifier
	TaxonomyCode    string    `json:"taxonomy_code"`
	HIPAACompliant  bool      `json:"hipaa_compliant"`
	FHIREndpoint    string    `json:"fhir_endpoint"`
	HL7Capabilities []string  `json:"hl7_capabilities"`
	AccreditationID string    `json:"accreditation_id"`
	LicenseNumber   string    `json:"license_number"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// EducationProvider represents an educational institution
type EducationProvider struct {
	ID              string    `json:"id"`
	OrganizationID  string    `json:"organization_id"`
	InstitutionType string    `json:"institution_type"` // university, school, training_center
	IPEDS           string    `json:"ipeds"`            // Integrated Postsecondary Education Data System ID
	NCES            string    `json:"nces"`             // National Center for Education Statistics ID
	FERPACompliant  bool      `json:"ferpa_compliant"`
	LTIEndpoint     string    `json:"lti_endpoint"`
	XAPIEndpoint    string    `json:"xapi_endpoint"`
	AccreditationID string    `json:"accreditation_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// HealthcareConsent represents healthcare-specific consent
type HealthcareConsent struct {
	ID                 string                 `json:"id"`
	UserID             string                 `json:"user_id"`
	ProviderID         string                 `json:"provider_id"`
	PatientID          string                 `json:"patient_id"`
	ConsentType        string                 `json:"consent_type"` // treatment, research, sharing, marketing
	MedicalPurposes    []string               `json:"medical_purposes"`
	DataCategories     []string               `json:"data_categories"` // demographics, clinical, genetic, imaging
	ShareWithProviders []string               `json:"share_with_providers"`
	HIPAAAuthorization bool                   `json:"hipaa_authorization"`
	ResearchConsent    bool                   `json:"research_consent"`
	MarketingConsent   bool                   `json:"marketing_consent"`
	EmergencyAccess    bool                   `json:"emergency_access"`
	ValidFrom          time.Time              `json:"valid_from"`
	ValidTo            *time.Time             `json:"valid_to"`
	Status             string                 `json:"status"`
	FHIRConsentID      string                 `json:"fhir_consent_id"`
	Metadata           map[string]interface{} `json:"metadata"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

// EducationConsent represents education-specific consent
type EducationConsent struct {
	ID                string                 `json:"id"`
	UserID            string                 `json:"user_id"`
	InstitutionID     string                 `json:"institution_id"`
	StudentID         string                 `json:"student_id"`
	ConsentType       string                 `json:"consent_type"` // directory, research, analytics, marketing
	EducationPurposes []string               `json:"education_purposes"`
	DataCategories    []string               `json:"data_categories"` // academic, behavioral, demographic, assessment
	ShareWithParties  []string               `json:"share_with_parties"`
	FERPAWaiver       bool                   `json:"ferpa_waiver"`
	ResearchConsent   bool                   `json:"research_consent"`
	AnalyticsConsent  bool                   `json:"analytics_consent"`
	MarketingConsent  bool                   `json:"marketing_consent"`
	ValidFrom         time.Time              `json:"valid_from"`
	ValidTo           *time.Time             `json:"valid_to"`
	Status            string                 `json:"status"`
	LTIConsentID      string                 `json:"lti_consent_id"`
	Metadata          map[string]interface{} `json:"metadata"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

// FHIR Consent Resource (simplified)
type FHIRConsent struct {
	ResourceType string `json:"resourceType"`
	ID           string `json:"id"`
	Status       string `json:"status"`
	Category     []struct {
		Coding []struct {
			System  string `json:"system"`
			Code    string `json:"code"`
			Display string `json:"display"`
		} `json:"coding"`
	} `json:"category"`
	Patient struct {
		Reference string `json:"reference"`
	} `json:"patient"`
	DateTime  string `json:"dateTime"`
	Performer []struct {
		Reference string `json:"reference"`
	} `json:"performer"`
	Policy []struct {
		Authority string `json:"authority"`
		URI       string `json:"uri"`
	} `json:"policy"`
	Provision struct {
		Type   string `json:"type"`
		Period struct {
			Start string `json:"start"`
			End   string `json:"end,omitempty"`
		} `json:"period"`
		Actor []struct {
			Role struct {
				Coding []struct {
					System  string `json:"system"`
					Code    string `json:"code"`
					Display string `json:"display"`
				} `json:"coding"`
			} `json:"role"`
			Reference struct {
				Reference string `json:"reference"`
			} `json:"reference"`
		} `json:"actor"`
		Action []struct {
			Coding []struct {
				System  string `json:"system"`
				Code    string `json:"code"`
				Display string `json:"display"`
			} `json:"coding"`
		} `json:"action"`
		Data []struct {
			Meaning   string `json:"meaning"`
			Reference struct {
				Reference string `json:"reference"`
			} `json:"reference"`
		} `json:"data"`
	} `json:"provision"`
}

// CreateHealthcareProvider creates a new healthcare provider
func CreateHealthcareProvider(hp HealthcareProvider) (*HealthcareProvider, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	hp.ID = uuid.NewString()
	now := time.Now().UTC()
	hp.CreatedAt = now
	hp.UpdatedAt = now

	hl7CapabilitiesJSON, _ := json.Marshal(hp.HL7Capabilities)

	_, err = db.Exec(context.Background(),
		`INSERT INTO healthcare_providers (id, organization_id, provider_type, npi, taxonomy_code, 
		                                  hipaa_compliant, fhir_endpoint, hl7_capabilities, 
		                                  accreditation_id, license_number, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10, $11, $12)`,
		hp.ID, hp.OrganizationID, hp.ProviderType, hp.NPI, hp.TaxonomyCode,
		hp.HIPAACompliant, hp.FHIREndpoint, string(hl7CapabilitiesJSON),
		hp.AccreditationID, hp.LicenseNumber, hp.CreatedAt, hp.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &hp, nil
}

// CreateEducationProvider creates a new education provider
func CreateEducationProvider(ep EducationProvider) (*EducationProvider, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	ep.ID = uuid.NewString()
	now := time.Now().UTC()
	ep.CreatedAt = now
	ep.UpdatedAt = now

	_, err = db.Exec(context.Background(),
		`INSERT INTO education_providers (id, organization_id, institution_type, ipeds, nces,
		                                 ferpa_compliant, lti_endpoint, xapi_endpoint,
		                                 accreditation_id, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		ep.ID, ep.OrganizationID, ep.InstitutionType, ep.IPEDS, ep.NCES,
		ep.FERPACompliant, ep.LTIEndpoint, ep.XAPIEndpoint,
		ep.AccreditationID, ep.CreatedAt, ep.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &ep, nil
}

// CreateHealthcareConsent creates a healthcare-specific consent
func CreateHealthcareConsent(hc HealthcareConsent) (*HealthcareConsent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	hc.ID = uuid.NewString()
	now := time.Now().UTC()
	hc.CreatedAt = now
	hc.UpdatedAt = now
	hc.ValidFrom = now

	if hc.Status == "" {
		hc.Status = "active"
	}

	medicalPurposesJSON, _ := json.Marshal(hc.MedicalPurposes)
	dataCategoriesJSON, _ := json.Marshal(hc.DataCategories)
	shareWithProvidersJSON, _ := json.Marshal(hc.ShareWithProviders)
	metadataJSON, _ := json.Marshal(hc.Metadata)

	_, err = db.Exec(context.Background(),
		`INSERT INTO healthcare_consents (id, user_id, provider_id, patient_id, consent_type,
		                                 medical_purposes, data_categories, share_with_providers,
		                                 hipaa_authorization, research_consent, marketing_consent,
		                                 emergency_access, valid_from, valid_to, status,
		                                 fhir_consent_id, metadata, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $8::jsonb, $9, $10, $11, $12, $13, $14, $15, $16, $17::jsonb, $18, $19)`,
		hc.ID, hc.UserID, hc.ProviderID, hc.PatientID, hc.ConsentType,
		string(medicalPurposesJSON), string(dataCategoriesJSON), string(shareWithProvidersJSON),
		hc.HIPAAAuthorization, hc.ResearchConsent, hc.MarketingConsent,
		hc.EmergencyAccess, hc.ValidFrom, hc.ValidTo, hc.Status,
		hc.FHIRConsentID, string(metadataJSON), hc.CreatedAt, hc.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &hc, nil
}

// CreateEducationConsent creates an education-specific consent
func CreateEducationConsent(ec EducationConsent) (*EducationConsent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	ec.ID = uuid.NewString()
	now := time.Now().UTC()
	ec.CreatedAt = now
	ec.UpdatedAt = now
	ec.ValidFrom = now

	if ec.Status == "" {
		ec.Status = "active"
	}

	educationPurposesJSON, _ := json.Marshal(ec.EducationPurposes)
	dataCategoriesJSON, _ := json.Marshal(ec.DataCategories)
	shareWithPartiesJSON, _ := json.Marshal(ec.ShareWithParties)
	metadataJSON, _ := json.Marshal(ec.Metadata)

	_, err = db.Exec(context.Background(),
		`INSERT INTO education_consents (id, user_id, institution_id, student_id, consent_type,
		                                education_purposes, data_categories, share_with_parties,
		                                ferpa_waiver, research_consent, analytics_consent,
		                                marketing_consent, valid_from, valid_to, status,
		                                lti_consent_id, metadata, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $8::jsonb, $9, $10, $11, $12, $13, $14, $15, $16, $17::jsonb, $18, $19)`,
		ec.ID, ec.UserID, ec.InstitutionID, ec.StudentID, ec.ConsentType,
		string(educationPurposesJSON), string(dataCategoriesJSON), string(shareWithPartiesJSON),
		ec.FERPAWaiver, ec.ResearchConsent, ec.AnalyticsConsent,
		ec.MarketingConsent, ec.ValidFrom, ec.ValidTo, ec.Status,
		ec.LTIConsentID, string(metadataJSON), ec.CreatedAt, ec.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &ec, nil
}

// ConvertToFHIRConsent converts a healthcare consent to FHIR format
func (hc *HealthcareConsent) ConvertToFHIRConsent() *FHIRConsent {
	fhir := &FHIRConsent{
		ResourceType: "Consent",
		ID:           hc.ID,
		Status:       hc.Status,
	}

	// Set category based on consent type
	fhir.Category = []struct {
		Coding []struct {
			System  string `json:"system"`
			Code    string `json:"code"`
			Display string `json:"display"`
		} `json:"coding"`
	}{
		{
			Coding: []struct {
				System  string `json:"system"`
				Code    string `json:"code"`
				Display string `json:"display"`
			}{
				{
					System:  "http://terminology.hl7.org/CodeSystem/consentcategorycodes",
					Code:    hc.ConsentType,
					Display: hc.ConsentType,
				},
			},
		},
	}

	// Set patient reference
	fhir.Patient.Reference = "Patient/" + hc.PatientID

	// Set date time
	fhir.DateTime = hc.CreatedAt.Format(time.RFC3339)

	// Set provision
	fhir.Provision.Type = "permit"
	fhir.Provision.Period.Start = hc.ValidFrom.Format(time.RFC3339)
	if hc.ValidTo != nil {
		fhir.Provision.Period.End = hc.ValidTo.Format(time.RFC3339)
	}

	return fhir
}

// GetHealthcareConsentsByProvider retrieves healthcare consents for a provider
func GetHealthcareConsentsByProvider(providerID string) ([]HealthcareConsent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(), healthcareConsentSelect+` WHERE provider_id = $1 ORDER BY created_at DESC`, providerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	consents := []HealthcareConsent{}
	for rows.Next() {
		item, err := scanHealthcareConsent(rows)
		if err != nil {
			return nil, err
		}
		consents = append(consents, *item)
	}
	return consents, rows.Err()
}

const healthcareConsentSelect = `SELECT id, user_id, provider_id, patient_id, consent_type,
	COALESCE(medical_purposes, 'null'::jsonb), COALESCE(data_categories, 'null'::jsonb), COALESCE(share_with_providers, 'null'::jsonb),
	hipaa_authorization, research_consent, marketing_consent, emergency_access, valid_from, valid_to, status,
	COALESCE(fhir_consent_id, ''), COALESCE(metadata, 'null'::jsonb), created_at, updated_at FROM healthcare_consents`

func GetHealthcareConsentByID(id string) (*HealthcareConsent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanHealthcareConsent(db.QueryRow(context.Background(), healthcareConsentSelect+` WHERE id = $1`, id))
}

func scanHealthcareConsent(row rowScanner) (*HealthcareConsent, error) {
	var item HealthcareConsent
	var purposes, categories, providers, metadata []byte
	err := row.Scan(&item.ID, &item.UserID, &item.ProviderID, &item.PatientID, &item.ConsentType, &purposes,
		&categories, &providers, &item.HIPAAAuthorization, &item.ResearchConsent, &item.MarketingConsent,
		&item.EmergencyAccess, &item.ValidFrom, &item.ValidTo, &item.Status, &item.FHIRConsentID,
		&metadata, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(purposes, &item.MedicalPurposes)
	_ = json.Unmarshal(categories, &item.DataCategories)
	_ = json.Unmarshal(providers, &item.ShareWithProviders)
	_ = json.Unmarshal(metadata, &item.Metadata)
	return &item, nil
}

// GetEducationConsentsByInstitution retrieves education consents for an institution
func GetEducationConsentsByInstitution(institutionID string) ([]EducationConsent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, user_id, institution_id, student_id, consent_type, education_purposes,
		        data_categories, share_with_parties, ferpa_waiver, research_consent,
		        analytics_consent, marketing_consent, valid_from, valid_to, status,
		        lti_consent_id, metadata, created_at, updated_at
		 FROM education_consents WHERE institution_id = $1 ORDER BY created_at DESC`, institutionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var consents []EducationConsent
	for rows.Next() {
		var ec EducationConsent
		var educationPurposesJSON, dataCategoriesJSON, shareWithPartiesJSON, metadataJSON string

		err := rows.Scan(&ec.ID, &ec.UserID, &ec.InstitutionID, &ec.StudentID, &ec.ConsentType,
			&educationPurposesJSON, &dataCategoriesJSON, &shareWithPartiesJSON,
			&ec.FERPAWaiver, &ec.ResearchConsent, &ec.AnalyticsConsent,
			&ec.MarketingConsent, &ec.ValidFrom, &ec.ValidTo, &ec.Status,
			&ec.LTIConsentID, &metadataJSON, &ec.CreatedAt, &ec.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(educationPurposesJSON), &ec.EducationPurposes)
		json.Unmarshal([]byte(dataCategoriesJSON), &ec.DataCategories)
		json.Unmarshal([]byte(shareWithPartiesJSON), &ec.ShareWithParties)
		json.Unmarshal([]byte(metadataJSON), &ec.Metadata)

		consents = append(consents, ec)
	}

	return consents, nil
}
