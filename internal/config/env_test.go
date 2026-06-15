package config

import (
	"testing"
)

func TestEnvBoolValidTrue(t *testing.T) {
	t.Setenv("TEST_ENV_BOOL_TRUE", "true")
	if !envBool("TEST_ENV_BOOL_TRUE", false) {
		t.Fatal("expected true")
	}
}

func TestEnvBoolEmptyUsesFallback(t *testing.T) {
	t.Setenv("TEST_ENV_BOOL_EMPTY", "")
	if !envBool("TEST_ENV_BOOL_EMPTY", true) {
		t.Fatal("expected fallback true")
	}
}

func TestLoadServiceURLsFrom_SkipsMalformed(t *testing.T) {
	urls := loadServiceURLsFrom([]string{
		"PATH=/bin",
		"SERVICE_WFA_URL=http://wfa",
		"MALFORMED_NO_EQUALS",
		"SERVICE__URL=http://empty-key",
		"SERVICE_NO_VALUE",
	})
	if urls["wfa"] != "http://wfa" {
		t.Fatalf("urls: %v", urls)
	}
}

func TestLoadServiceURLsFrom_SkipsNonServicePrefix(t *testing.T) {
	urls := loadServiceURLsFrom([]string{"APP_NAME=test"})
	if len(urls) != 0 {
		t.Fatalf("urls: %v", urls)
	}
}
