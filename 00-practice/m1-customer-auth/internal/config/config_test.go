package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotEnvParsingAndEnvironmentPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	contents := "# local config\nDATABASE_URL=postgres://localhost/db\nJWT_SECRET=synthetic-secret-value\n"
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	values, err := loadDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := value("DATABASE_URL", values); got != "postgres://localhost/db" {
		t.Fatalf("file value = %q", got)
	}

	t.Setenv("JWT_SECRET", "environment-secret-value")
	if got := value("JWT_SECRET", values); got != "environment-secret-value" {
		t.Fatalf("environment value = %q, want environment override", got)
	}
}

func TestDotEnvRejectsMalformedAndDuplicateEntries(t *testing.T) {
	for _, contents := range []string{
		"not-an-assignment\n",
		"DATABASE_URL=first\nDATABASE_URL=second\n",
		"1INVALID=value\n",
	} {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadDotEnv(path); err == nil {
			t.Fatalf("loadDotEnv(%q) error = nil, want error", contents)
		}
	}
}
