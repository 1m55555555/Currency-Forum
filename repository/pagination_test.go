package repository

import (
	"exchangeapp/config"
	"testing"
)

func TestNormalizePage(t *testing.T) {
	if got := NormalizePage(0); got != 1 {
		t.Fatalf("expected page 1, got %d", got)
	}
	if got := NormalizePage(3); got != 3 {
		t.Fatalf("expected page 3, got %d", got)
	}
}

func TestNormalizePageSize(t *testing.T) {
	config.AppConfig = &config.Config{}
	config.AppConfig.Query.DefaultPageSize = 12
	config.AppConfig.Query.MaxPageSize = 30

	if got := NormalizePageSize(0); got != 12 {
		t.Fatalf("expected default page size 12, got %d", got)
	}
	if got := NormalizePageSize(100); got != 30 {
		t.Fatalf("expected max page size 30, got %d", got)
	}
	if got := NormalizePageSize(18); got != 18 {
		t.Fatalf("expected page size 18, got %d", got)
	}
}
