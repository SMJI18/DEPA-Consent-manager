package main

import (
	"context"
	"depa-consent-backend/config"
	"depa-consent-backend/models"
	"encoding/json"
	"log"
	"os"
	"time"
)

func main() {
	if os.Getenv("DATABASE_URL") == "" {
		log.Fatal("set DATABASE_URL to a restricted audit-reader connection")
	}
	db := config.InitDB()
	defer db.Close()
	models.InitDB(db)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	report, err := models.InspectAuditChain(ctx)
	if err != nil {
		log.Fatal("could not read the audit chain")
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil || !report.Valid || report.HeadHash == "" {
		log.Fatal("could not produce a valid nonempty audit checkpoint")
	}
}
