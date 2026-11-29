package main

import (
	"depa-consent-backend/config"
	"depa-consent-backend/models"
	"depa-consent-backend/routes"
	"depa-consent-backend/services"
	"log"
	"os"
	"strings"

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

	db := config.InitDB()
	models.InitDB(db)
	defer db.Close()

	services.GetEventBus()
	services.GetWebSocketHub()
	services.GetWebhookService()
	services.GetNotificationService()

	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal(err)
	}
	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173,http://127.0.0.1:5173"
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     originsList(origins),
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
	log.Printf("Server running on port %s", port)
	host := os.Getenv("BIND_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	if err := r.Run(host + ":" + port); err != nil {
		log.Fatal(err)
	}
}

func originsList(value string) []string {
	var origins []string
	for _, origin := range strings.Split(value, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" && !strings.Contains(origin, "*") {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		log.Fatal("CORS_ORIGINS must contain explicit origins")
	}
	return origins
}
