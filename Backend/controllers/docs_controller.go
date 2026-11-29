package controllers

import (
	"depa-consent-backend/docs"
	"depa-consent-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// GetOpenAPISpec returns the OpenAPI specification
func GetOpenAPISpec(c *gin.Context) {
	var spec interface{}
	err := yaml.Unmarshal(docs.OpenAPI, &spec)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to parse API specification")
		return
	}

	c.Header("Content-Type", "application/json")
	c.JSON(http.StatusOK, spec)
}

// GetAPIDocumentation returns API documentation in HTML format
func GetAPIDocumentation(c *gin.Context) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>DEPA Consent Manager API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui.css" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@3.52.5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: '/api/docs/openapi.json',
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`

	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, html)
}

// GetSDKInfo returns information about available SDKs
func GetSDKInfo(c *gin.Context) {
	sdkInfo := map[string]interface{}{
		"available_sdks": []map[string]interface{}{
			{
				"language":    "JavaScript/TypeScript",
				"name":        "depa-consent-js",
				"version":     "1.0.0",
				"description": "JavaScript/TypeScript SDK for DEPA Consent Manager",
				"npm_package": "@depa/consent-manager",
				"github":      "https://github.com/depa/consent-manager-js",
				"examples": map[string]string{
					"install": "npm install @depa/consent-manager",
					"usage": `
import { DEPAConsentManager } from '@depa/consent-manager';

const client = new DEPAConsentManager({
  baseURL: 'https://api.depa-consent.com',
  clientId: 'your-client-id',
  clientSecret: 'your-client-secret'
});

// Create consent
const consent = await client.consents.create({
  user_id: 'user-123',
  purposes: ['analytics', 'personalization'],
  vendors: ['vendor1', 'vendor2']
});

// Verify consent
const verification = await client.verify({
  user_id: 'user-123',
  asset_key: 'user_profile',
  purpose: 'analytics',
  action: 'read'
});`,
				},
			},
			{
				"language":     "Python",
				"name":         "depa-consent-python",
				"version":      "1.0.0",
				"description":  "Python SDK for DEPA Consent Manager",
				"pypi_package": "depa-consent-manager",
				"github":       "https://github.com/depa/consent-manager-python",
				"examples": map[string]string{
					"install": "pip install depa-consent-manager",
					"usage": `
from depa_consent import DEPAConsentManager

client = DEPAConsentManager(
    base_url='https://api.depa-consent.com',
    client_id='your-client-id',
    client_secret='your-client-secret'
)

# Create consent
consent = client.consents.create(
    user_id='user-123',
    purposes=['analytics', 'personalization'],
    vendors=['vendor1', 'vendor2']
)

# Verify consent
verification = client.verify(
    user_id='user-123',
    asset_key='user_profile',
    purpose='analytics',
    action='read'
)`,
				},
			},
			{
				"language":    "Go",
				"name":        "depa-consent-go",
				"version":     "1.0.0",
				"description": "Go SDK for DEPA Consent Manager",
				"go_module":   "github.com/depa/consent-manager-go",
				"github":      "https://github.com/depa/consent-manager-go",
				"examples": map[string]string{
					"install": "go get github.com/depa/consent-manager-go",
					"usage": `
package main

import (
    "github.com/depa/consent-manager-go"
)

func main() {
    client := depa.NewClient(&depa.Config{
        BaseURL:      "https://api.depa-consent.com",
        ClientID:     "your-client-id",
        ClientSecret: "your-client-secret",
    })

    // Create consent
    consent, err := client.Consents.Create(&depa.ConsentRequest{
        UserID:   "user-123",
        Purposes: []string{"analytics", "personalization"},
        Vendors:  []string{"vendor1", "vendor2"},
    })

    // Verify consent
    verification, err := client.Verify(&depa.VerifyRequest{
        UserID:   "user-123",
        AssetKey: "user_profile",
        Purpose:  "analytics",
        Action:   "read",
    })
}`,
				},
			},
			{
				"language":       "Java",
				"name":           "depa-consent-java",
				"version":        "1.0.0",
				"description":    "Java SDK for DEPA Consent Manager",
				"maven_artifact": "com.depa:consent-manager:1.0.0",
				"github":         "https://github.com/depa/consent-manager-java",
				"examples": map[string]string{
					"install": `
<dependency>
    <groupId>com.depa</groupId>
    <artifactId>consent-manager</artifactId>
    <version>1.0.0</version>
</dependency>`,
					"usage": `
import com.depa.consent.DEPAConsentManager;
import com.depa.consent.models.*;

DEPAConsentManager client = new DEPAConsentManager.Builder()
    .baseUrl("https://api.depa-consent.com")
    .clientId("your-client-id")
    .clientSecret("your-client-secret")
    .build();

// Create consent
ConsentRequest request = new ConsentRequest()
    .setUserId("user-123")
    .setPurposes(Arrays.asList("analytics", "personalization"))
    .setVendors(Arrays.asList("vendor1", "vendor2"));

Consent consent = client.consents().create(request);

// Verify consent
VerifyRequest verifyRequest = new VerifyRequest()
    .setUserId("user-123")
    .setAssetKey("user_profile")
    .setPurpose("analytics")
    .setAction("read");

VerifyResponse verification = client.verify(verifyRequest);`,
				},
			},
		},
		"postman_collection": map[string]interface{}{
			"name":         "DEPA Consent Manager API",
			"description":  "Complete Postman collection for testing the API",
			"download_url": "/api/docs/postman-collection.json",
		},
		"code_examples": map[string]interface{}{
			"github_repository": "https://github.com/depa/consent-manager-examples",
			"examples": []map[string]string{
				{
					"name":        "Basic Consent Flow",
					"description": "Complete example of creating and verifying consent",
					"language":    "JavaScript",
					"file":        "examples/basic-consent-flow.js",
				},
				{
					"name":        "Healthcare Integration",
					"description": "HIPAA-compliant healthcare consent management",
					"language":    "Python",
					"file":        "examples/healthcare-consent.py",
				},
				{
					"name":        "Education Integration",
					"description": "FERPA-compliant education consent management",
					"language":    "Java",
					"file":        "examples/EducationConsent.java",
				},
				{
					"name":        "Real-time Webhooks",
					"description": "Setting up and handling webhook notifications",
					"language":    "Go",
					"file":        "examples/webhook-handler.go",
				},
			},
		},
	}

	utils.SuccessResponse(c, sdkInfo)
}

// GetPostmanCollection returns a Postman collection for the API
func GetPostmanCollection(c *gin.Context) {
	collection := map[string]interface{}{
		"info": map[string]interface{}{
			"name":        "DEPA Consent Manager API",
			"description": "Complete API collection for DEPA Consent Manager",
			"version":     "1.0.0",
			"schema":      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		"auth": map[string]interface{}{
			"type": "bearer",
			"bearer": []map[string]interface{}{
				{
					"key":   "token",
					"value": "{{access_token}}",
					"type":  "string",
				},
			},
		},
		"variable": []map[string]interface{}{
			{
				"key":   "base_url",
				"value": "http://localhost:8080",
				"type":  "string",
			},
			{
				"key":   "access_token",
				"value": "",
				"type":  "string",
			},
		},
		"item": []map[string]interface{}{
			{
				"name": "Authentication",
				"item": []map[string]interface{}{
					{
						"name": "Login",
						"request": map[string]interface{}{
							"method": "POST",
							"header": []map[string]interface{}{
								{
									"key":   "Content-Type",
									"value": "application/json",
								},
							},
							"body": map[string]interface{}{
								"mode": "raw",
								"raw":  `{"email": "user@example.com", "password": "password123"}`,
							},
							"url": map[string]interface{}{
								"raw":  "{{base_url}}/auth/login",
								"host": []string{"{{base_url}}"},
								"path": []string{"auth", "login"},
							},
						},
					},
					{
						"name": "Client Token",
						"request": map[string]interface{}{
							"method": "POST",
							"header": []map[string]interface{}{
								{
									"key":   "Content-Type",
									"value": "application/json",
								},
							},
							"body": map[string]interface{}{
								"mode": "raw",
								"raw":  `{"client_id": "client_123", "client_secret": "secret_456"}`,
							},
							"url": map[string]interface{}{
								"raw":  "{{base_url}}/auth/token",
								"host": []string{"{{base_url}}"},
								"path": []string{"auth", "token"},
							},
						},
					},
				},
			},
			{
				"name": "Consent Management",
				"item": []map[string]interface{}{
					{
						"name": "Create Consent",
						"request": map[string]interface{}{
							"method": "POST",
							"header": []map[string]interface{}{
								{
									"key":   "Content-Type",
									"value": "application/json",
								},
							},
							"body": map[string]interface{}{
								"mode": "raw",
								"raw":  `{"user_id": "user-123", "purposes": ["analytics"], "vendors": ["vendor1"]}`,
							},
							"url": map[string]interface{}{
								"raw":  "{{base_url}}/consents",
								"host": []string{"{{base_url}}"},
								"path": []string{"consents"},
							},
						},
					},
					{
						"name": "Verify Consent",
						"request": map[string]interface{}{
							"method": "POST",
							"header": []map[string]interface{}{
								{
									"key":   "Content-Type",
									"value": "application/json",
								},
							},
							"body": map[string]interface{}{
								"mode": "raw",
								"raw":  `{"client_id": "client_123", "user_id": "user-123", "asset_key": "user_profile", "purpose": "analytics", "action": "read"}`,
							},
							"url": map[string]interface{}{
								"raw":  "{{base_url}}/verify",
								"host": []string{"{{base_url}}"},
								"path": []string{"verify"},
							},
						},
					},
				},
			},
		},
	}

	c.Header("Content-Type", "application/json")
	utils.SuccessResponse(c, collection)
}

// GetAPIMetrics returns API usage metrics and statistics
func GetAPIMetrics(c *gin.Context) {
	GetAdminDashboard(c)
}
