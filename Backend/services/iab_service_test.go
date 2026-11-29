package services

import (
	"slices"
	"testing"
)

func TestGenerateTCString(t *testing.T) {
	purposes := []string{"analytics"}
	vendors := []string{"vendor-a"}
	if got := GenerateTCString(purposes, vendors); got != "" {
		t.Fatalf("expected no consent string without an encoder, got %q", got)
	}
	t.Cleanup(func() { SetTCGenerator(nil) })
	SetTCGenerator(func(p, v []string) string {
		if !slices.Equal(p, purposes) || !slices.Equal(v, vendors) {
			t.Fatalf("encoder received %v, %v", p, v)
		}
		return "configured-encoder-output"
	})
	if got := GenerateTCString(purposes, vendors); got != "configured-encoder-output" {
		t.Fatalf("unexpected encoder result %q", got)
	}
}
