package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotEnvParsingAndEnvironmentPrecedences(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("REDIS_URL=redis://localhost:6379/0\nJWT_SECRET=file-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	values, err := loadDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := value("REDIS_URL", values); got != "redis://localhost:6379/0" {
		t.Fatalf("file value = %q", got)
	}
	t.Setenv("JWT_SECRET", "environment-secret")
	if got := value("JWT_SECRET", values); got != "environment-secret" {
		t.Fatalf("environment value = %q, want environment override", got)
	}
}

func TestDotEnvRejectsMalformedAndDuplicateEntries(t *testing.T) {
	for _, contents := range []string{
		"not-an-assignment",
		"REDIS_URL=first\nREDIS_URL=second\n",
		"1INVALID=value",
	} {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadDotEnv(path); err == nil {
			t.Fatalf("loadDotEnv(%q) error = nil, want error", err)
		}
	}
}

func TestParseBaseURLRejectsPathsCredentialsAndQueries(t *testing.T) {
	for _, row := range []string{
		"http://customer.example/v1",
		"http://user:password@customer.example",
		"http://customer.example?token=value",
		"http://customer.example#fragment",
		"http://:8081",
	} {
		if _, err := parseBaseURL("CUSTOMER_SERVICE_URL", row); err == nil {
			t.Errorf("parseBaseURL(%q) error = nil, want error", row)
		}
	}
}
