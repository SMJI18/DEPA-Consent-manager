package routes

import (
	"depa-consent-backend/controllers"
	"depa-consent-backend/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterRoutes(r *gin.Engine, db *pgxpool.Pool) {
	r.Use(func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		}
	}, middlewares.AuditLogger())

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "DEPA Consent Manager API running"})
	})
	r.GET("/health", func(c *gin.Context) {
		if err := db.Ping(c.Request.Context()); err != nil {
			c.JSON(503, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(200, gin.H{"status": "healthy"})
	})

	auth := r.Group("/auth", middlewares.RateLimitMiddleware(40))
	{
		auth.POST("/login", controllers.Login)
		auth.POST("/token", controllers.ClientToken)
	}

	r.POST("/users", middlewares.RateLimitMiddleware(30), controllers.CreateUser)
	user := r.Group("/users", middlewares.AuthMiddleware())
	{
		user.GET(":id", controllers.GetUser)
		user.GET("/me", controllers.GetCurrentUser)
		user.GET("/me/grants", controllers.GetMyGrants)
		user.POST("/me/grants/:id/revoke", controllers.RevokeMyGrant)
		user.GET(":id/consents", controllers.GetUserConsents)
	}

	consent := r.Group("/consents", middlewares.AuthMiddleware())
	{
		consent.POST("", controllers.CreateConsent)
		consent.POST(":id/revoke", controllers.RevokeConsent)
	}

	// Consent request workflow
	consentRequests := r.Group("/consent-requests", middlewares.AuthMiddleware())
	{
		consentRequests.POST("", controllers.CreateConsentRequest)
		consentRequests.GET("/:id", controllers.GetConsentRequest)
		consentRequests.POST("/:id/approve", controllers.ApproveConsentRequest)
		consentRequests.POST("/:id/reject", controllers.RejectConsentRequest)
		consentRequests.GET("/user/:user_id", controllers.GetConsentRequestsByUser)
		consentRequests.GET("/requester", controllers.GetConsentRequestsByRequester)
	}

	// Real-time features
	realtime := r.Group("/realtime", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		realtime.GET("/ws", controllers.HandleWebSocket)
		realtime.GET("/events", controllers.GetRecentEvents)
		realtime.POST("/notify", controllers.SendRealtimeNotification)
		realtime.GET("/stats", controllers.GetWebSocketStats)
		realtime.POST("/test", controllers.TestWebSocket)
	}

	// Webhook management
	webhooks := r.Group("/webhooks", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		webhooks.POST("", controllers.CreateWebhook)
		webhooks.GET("", controllers.GetWebhooks)
		webhooks.DELETE("/:id", controllers.DeleteWebhook)
		webhooks.GET("/:id/deliveries", controllers.GetWebhookDeliveries)
		webhooks.POST("/deliveries/:delivery_id/retry", controllers.RetryWebhookDelivery)
		webhooks.POST("/:id/test", controllers.TestWebhook)
	}

	// Healthcare integration
	healthcare := r.Group("/healthcare", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		healthcare.POST("/providers", controllers.CreateHealthcareProvider)
		healthcare.POST("/consents", controllers.CreateHealthcareConsent)
		healthcare.GET("/consents", controllers.GetHealthcareConsents)
		healthcare.GET("/consents/fhir/:id", controllers.GetFHIRConsent)
		healthcare.POST("/compliance/hipaa", controllers.ValidateHIPAACompliance)
		healthcare.GET("/data-categories", controllers.GetHealthcareDataCategories)
	}

	// Education integration
	education := r.Group("/education", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		education.POST("/providers", controllers.CreateEducationProvider)
		education.POST("/consents", controllers.CreateEducationConsent)
		education.GET("/consents", controllers.GetEducationConsents)
		education.POST("/compliance/ferpa", controllers.ValidateFERPACompliance)
		education.GET("/data-categories", controllers.GetEducationDataCategories)
	}

	// API Documentation
	docs := r.Group("/api/docs")
	{
		docs.GET("/", controllers.GetAPIDocumentation)
		docs.GET("/openapi.json", controllers.GetOpenAPISpec)
		docs.GET("/sdk", controllers.GetSDKInfo)
		docs.GET("/postman-collection.json", controllers.GetPostmanCollection)
		docs.GET("/metrics", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"), controllers.GetAPIMetrics)
	}

	// Notification system
	notifications := r.Group("/notifications", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		notifications.POST("", controllers.SendNotification)
		notifications.GET("/:recipient_id", controllers.GetNotifications)
		notifications.POST("/:id/read", controllers.MarkNotificationAsRead)
		notifications.POST("/bulk", controllers.SendBulkNotification)
		notifications.POST("/template", controllers.SendTemplateNotification)
		notifications.POST("/test", controllers.TestNotification)
		notifications.GET("/stats", controllers.GetNotificationStats)

		// Templates
		notifications.POST("/templates", controllers.CreateNotificationTemplate)
		notifications.GET("/templates", controllers.GetNotificationTemplates)
		notifications.GET("/templates/:id", controllers.GetNotificationTemplate)

		// Preferences
		notifications.GET("/preferences/:user_id", controllers.GetNotificationPreferences)
		notifications.PUT("/preferences/:user_id", controllers.UpdateNotificationPreferences)
	}

	// CMP config endpoint for frontend to load purposes/vendors
	r.GET("/cmp/config", controllers.GetCMPConfig)

	r.POST("/verify", middlewares.ClientAuthMiddleware(), controllers.Verify)
	r.GET("/organization/assets", middlewares.AuthMiddleware(), middlewares.RequireRole("institution_admin"), controllers.GetOrganizationAssets)
	r.POST("/organization/assets", middlewares.AuthMiddleware(), middlewares.RequireRole("institution_admin"), controllers.CreateAsset)
	r.GET("/activity", middlewares.AuthMiddleware(), controllers.GetAuditLogs)
	r.POST("/organizations/signup", middlewares.RateLimitMiddleware(30), controllers.OrganizationSignup)

	client := r.Group("/clients", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		client.POST("", controllers.CreateClient)
		client.POST(":id/rotate", controllers.RotateClientSecret)
		client.GET("", controllers.GetClients)
	}

	admin := r.Group("/admin", middlewares.AuthMiddleware(), middlewares.RequireRole("system_admin"))
	{
		admin.POST("/templates", controllers.CreateTemplate)
		admin.GET("/templates", controllers.GetTemplates)
		admin.PUT("/templates", controllers.UpdateTemplateHandler)
		admin.DELETE("/templates/:id", controllers.DeleteTemplateHandler)

		// Purposes
		admin.POST("/purposes", controllers.CreatePurpose)
		admin.GET("/purposes", controllers.GetPurposes)
		admin.PUT("/purposes", controllers.UpdatePurposeHandler)
		admin.DELETE("/purposes/:id", controllers.DeletePurposeHandler)

		// Vendors
		admin.POST("/vendors", controllers.CreateVendorHandler)
		admin.GET("/vendors", controllers.GetVendors)
		admin.PUT("/vendors", controllers.UpdateVendorHandler)
		admin.DELETE("/vendors/:id", controllers.DeleteVendorHandler)
		admin.POST("/assets", controllers.CreateAsset)
		admin.GET("/assets", controllers.GetAssets)
		admin.GET("/organizations", controllers.ListOrganizationsByStatus)
		admin.POST("/organizations/:id/approve", controllers.ApproveOrganization)
		admin.POST("/organizations/:id/reject", controllers.RejectOrganization)

		// Consent request management
		admin.GET("/consent-requests/pending", controllers.GetPendingConsentRequests)
		admin.POST("/consent-requests/expire", controllers.ExpireConsentRequests)

		// Enhanced admin workflows
		admin.GET("/dashboard", controllers.GetAdminDashboard)
		admin.POST("/workflows", controllers.CreateWorkflow)
		admin.GET("/workflows", controllers.GetWorkflows)
		admin.PUT("/workflows/:id/state", controllers.UpdateWorkflowState)
		admin.POST("/bulk-operations", controllers.CreateBulkOperation)
		admin.GET("/bulk-operations", controllers.GetBulkOperations)
		admin.POST("/workflows/escalate", controllers.EscalateWorkflows)
		admin.GET("/compliance/report", controllers.GetComplianceReport)
		admin.GET("/system/health", controllers.GetSystemHealth)
		admin.GET("/export", controllers.ExportData)

		// Audit logs
		admin.GET("/audit", controllers.GetAuditLogs)
		admin.GET("/audit/verify", controllers.VerifyAuditChain)
	}
}
