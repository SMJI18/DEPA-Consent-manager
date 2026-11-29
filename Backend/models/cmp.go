package models

import (
	"sync"
	"time"
)

// CMPConfig is the payload returned to the frontend to configure the CMP UI.
type CMPConfig struct {
	Purposes  []Purpose         `json:"purposes"`
	Vendors   []Vendor          `json:"vendors"`
	Templates []ConsentTemplate `json:"templates"`
}

var (
	cmpCache    *CMPConfig
	cmpCacheMu  sync.Mutex
	cmpCacheTS  time.Time
	cmpCacheTTL = 30 * time.Second
)

// InvalidateCMPConfigCache clears the cached CMP config. Call this after any
// write that modifies purposes, vendors, or templates.
func InvalidateCMPConfigCache() {
	cmpCacheMu.Lock()
	defer cmpCacheMu.Unlock()
	cmpCache = nil
}

// GetCMPConfig aggregates purposes, vendors and templates into a single config
// object for the frontend CMP to consume. Results are cached for a short TTL.
func GetCMPConfig() (*CMPConfig, error) {
	cmpCacheMu.Lock()
	if cmpCache != nil && time.Since(cmpCacheTS) < cmpCacheTTL {
		cached := cmpCache
		cmpCacheMu.Unlock()
		return cached, nil
	}
	cmpCacheMu.Unlock()

	purposes, err := GetAllPurposes()
	if err != nil {
		return nil, err
	}
	vendors, err := GetAllVendors()
	if err != nil {
		return nil, err
	}
	templates, err := GetConsentTemplates()
	if err != nil {
		return nil, err
	}
	cfg := &CMPConfig{Purposes: purposes, Vendors: vendors, Templates: templates}

	cmpCacheMu.Lock()
	cmpCache = cfg
	cmpCacheTS = time.Now()
	cmpCacheMu.Unlock()

	return cfg, nil
}
