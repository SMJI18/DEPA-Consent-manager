package services

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Cached entry for simple in-memory caching of IP lookups.
type geoCacheEntry struct {
	region string
	ts     time.Time
}

var (
	geoCacheMu sync.Mutex
	geoCache   = map[string]geoCacheEntry{}
	cacheTTL   = 10 * time.Minute
)

// countryToRegion maps a country code to a high-level jurisdiction bucket.
func countryToRegion(cc string) string {
	cc = strings.ToUpper(cc)
	if cc == "US" {
		return "US"
	}
	if cc == "IN" {
		return "IN"
	}
	// Simple EU membership check for common country codes. Expand as needed.
	eu := map[string]bool{"AT": true, "BE": true, "BG": true, "HR": true, "CY": true, "CZ": true, "DK": true, "EE": true, "FI": true, "FR": true, "DE": true, "GR": true, "HU": true, "IE": true, "IT": true, "LV": true, "LT": true, "LU": true, "MT": true, "NL": true, "PL": true, "PT": true, "RO": true, "SK": true, "SI": true, "ES": true, "SE": true}
	if eu[cc] {
		return "EU"
	}
	return "OTHER"
}

// DetectRegionFromIP is a best-effort region detector for consent purposes.
// Behavior:
//   - If ip == "" returns "" (unknown caller IP)
//   - If environment variable IPINFO_TOKEN is set, will call ipinfo.io and map
//     the returned country to EU/US/IN/OTHER and cache the result for a short TTL.
//   - If no token is configured, returns "UNKNOWN" to indicate undetermined.
func DetectRegionFromIP(ip string) (string, error) {
	if ip == "" {
		return "", nil
	}

	// Check cache
	geoCacheMu.Lock()
	if e, ok := geoCache[ip]; ok {
		if time.Since(e.ts) < cacheTTL {
			geoCacheMu.Unlock()
			return e.region, nil
		}
		delete(geoCache, ip)
	}
	geoCacheMu.Unlock()

	token := os.Getenv("IPINFO_TOKEN")
	if token == "" {
		// No external provider configured — return a deterministic placeholder.
		geoCacheMu.Lock()
		geoCache[ip] = geoCacheEntry{region: "UNKNOWN", ts: time.Now()}
		geoCacheMu.Unlock()
		return "UNKNOWN", nil
	}

	// Call ipinfo.io
	url := "https://ipinfo.io/" + ip + "/json?token=" + token
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		// network error — cache as UNKNOWN to avoid hammering
		geoCacheMu.Lock()
		geoCache[ip] = geoCacheEntry{region: "UNKNOWN", ts: time.Now()}
		geoCacheMu.Unlock()
		return "UNKNOWN", err
	}
	defer resp.Body.Close()

	var data struct {
		Country string `json:"country"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		geoCacheMu.Lock()
		geoCache[ip] = geoCacheEntry{region: "UNKNOWN", ts: time.Now()}
		geoCacheMu.Unlock()
		return "UNKNOWN", err
	}

	region := countryToRegion(data.Country)
	geoCacheMu.Lock()
	geoCache[ip] = geoCacheEntry{region: region, ts: time.Now()}
	geoCacheMu.Unlock()
	return region, nil
}
