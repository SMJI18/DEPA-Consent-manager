package main

import (
	"context"
	"crypto/subtle"
	"depa-consent-backend/config"
	"depa-consent-backend/middlewares"
	"depa-consent-backend/models"
	"depa-consent-backend/routes"
	"depa-consent-backend/services"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters")
	}
	environment := os.Getenv("APP_ENV")
	if environment != "" && environment != "development" && environment != "production" {
		log.Fatal("APP_ENV must be development or production")
	}
	production := environment == "production"
	if production {
		mailKey := os.Getenv("MAIL_TOKEN_SECRET")
		if !validProductionSecret(mailKey) || !validProductionSecret(os.Getenv("JWT_SECRET")) ||
			subtle.ConstantTimeCompare([]byte(mailKey), []byte(os.Getenv("JWT_SECRET"))) == 1 || os.Getenv("DEV_EMAIL_DIR") != "" {
			log.Fatal("production requires a separate mail token secret and a disabled development spool")
		}
		if err := services.ValidateAccountMail(); err != nil {
			log.Fatal(err)
		}
		gin.SetMode(gin.ReleaseMode)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	db := config.InitDB()
	models.InitDB(db)
	defer db.Close()
	if production {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := config.CheckRuntimeRole(ctx, db)
		cancel()
		if err != nil {
			log.Fatal(err)
		}
	}

	services.GetEventBus()
	services.GetWebSocketHub()
	services.GetWebhookService()
	legacyNotifications := services.GetNotificationService()
	defer legacyNotifications.Stop()

	r := gin.New()
	r.Use(middlewares.RequestLog(), gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ interface{}) {
		slog.Error("recovered request panic", "request_id", c.GetString("request_id"))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"success": false, "code": "internal_error", "error": "Internal request error", "request_id": c.GetString("request_id")})
	}), func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	r.RemoteIPHeaders = []string{"X-Forwarded-For"}
	if err := r.SetTrustedProxies(splitList(os.Getenv("TRUSTED_PROXY_CIDRS"))); err != nil {
		log.Fatal("invalid trusted proxy addresses")
	}
	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		if production {
			log.Fatal("set CORS_ORIGINS to the explicit HTTPS browser origins")
		}
		origins = "http://localhost:5173,http://127.0.0.1:5173"
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     originsList(origins, production),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		AllowCredentials: false,
		MaxAge:           12 * 3600,
	}))
	routes.RegisterRoutes(r, db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := os.Getenv("BIND_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	server := &http.Server{
		Addr: net.JoinHostPort(host, port), Handler: r,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		log.Fatal("could not bind the API listener")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var workers sync.WaitGroup
	runWorker := func(interval, timeout time.Duration, operation string, task func(context.Context) error) {
		workers.Go(func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for ctx.Err() == nil {
				taskCtx, cancel := context.WithTimeout(ctx, timeout)
				err := task(taskCtx)
				cancel()
				if err != nil && ctx.Err() == nil {
					slog.Error("background task failed", "operation", operation)
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		})
	}
	days := 7
	if value := os.Getenv("CONSENT_REMINDER_DAYS"); value != "" {
		var err error
		days, err = strconv.Atoi(value)
		if err != nil || days < 1 || days > 90 {
			log.Fatal("CONSENT_REMINDER_DAYS must be between 1 and 90")
		}
	}
	runWorker(time.Hour, 10*time.Second, "credential_cleanup", models.PurgeExpiredSessions)
	runWorker(time.Minute, 12*time.Second, "consent_reminders", func(ctx context.Context) error {
		return models.GenerateExpiryNotifications(ctx, days)
	})
	runWorker(time.Second, 18*time.Second, "account_mail", func(ctx context.Context) error {
		_, state, err := models.DispatchAccountMail(ctx, services.AccountMailKey(), services.DeliverAccountMail)
		if state == "failed" {
			slog.Warn("account email failed permanently")
		}
		return err
	})
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	slog.Info("API listening", "port", port)
	select {
	case <-ctx.Done():
	case err := <-served:
		if err != http.ErrServerClosed {
			slog.Error("API listener exited unexpectedly")
		}
	}
	stop()
	drain, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		_ = server.Close()
	}
	workers.Wait()
}

func splitList(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func validProductionSecret(value string) bool {
	characters := make(map[byte]struct{})
	for i := range len(value) {
		characters[value[i]] = struct{}{}
	}
	return len(value) >= 32 && len(characters) >= 12
}

func originsList(value string, production bool) []string {
	origins := splitList(value)
	if len(origins) == 0 {
		log.Fatal("CORS_ORIGINS must contain explicit origins")
	}
	for _, origin := range origins {
		if strings.Contains(origin, "*") || (production && !strings.HasPrefix(origin, "https://")) {
			log.Fatal("invalid browser origin configuration")
		}
	}
	return origins
}
