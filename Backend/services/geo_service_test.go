package services

import (
	"os"
	"testing"
)

func TestDetectRegionFromIP_Empty(t *testing.T) {
	r, err := DetectRegionFromIP("")
	if err != nil {
		t.Fatalf("expected no error for empty ip, got: %v", err)
	}
	if r != "" {
		t.Fatalf("expected empty region for empty ip, got: %q", r)
	}
}

func TestDetectRegionFromIP_NoToken(t *testing.T) {
	// Ensure IPINFO_TOKEN is unset so behavior is deterministic.
	prev := os.Getenv("IPINFO_TOKEN")
	os.Unsetenv("IPINFO_TOKEN")
	defer os.Setenv("IPINFO_TOKEN", prev)

	r, _ := DetectRegionFromIP("1.1.1.1")
	if r != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN without token, got: %q", r)
	}
}
