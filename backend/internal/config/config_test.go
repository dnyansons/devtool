package config

import (
	"strings"
	"testing"
)

func TestLoadSecurityDefaultsAndIsolation(t *testing.T) {
	t.Setenv("CODE_RUNNER_MODE", "")
	t.Setenv("ADMIN_TOKEN", "")
	t.Setenv("ANALYTICS_TOKEN", "analytics-only-secret")
	t.Setenv("DB_USER", "app_rw")
	t.Setenv("DB_PASSWORD", "app-secret")
	t.Setenv("SANDBOX_DB_USER", "")
	t.Setenv("SANDBOX_DB_PASSWORD", "")

	cfg := Load()
	if cfg.CodeRunnerMode != "disabled" {
		t.Fatalf("unset CODE_RUNNER_MODE = %q, want disabled", cfg.CodeRunnerMode)
	}
	if cfg.AdminToken != "" {
		t.Fatalf("ADMIN_TOKEN must not inherit ANALYTICS_TOKEN; got %q", cfg.AdminToken)
	}
	if cfg.SandboxCredentialsIsolated() {
		t.Fatalf("expected SandboxCredentialsIsolated()=false when SANDBOX_DB_USER is unset")
	}

	// Unrecognized CODE_RUNNER_MODE must also fail closed to disabled.
	t.Setenv("CODE_RUNNER_MODE", "unsafe_mode")
	cfgBad := Load()
	if cfgBad.CodeRunnerMode != "disabled" {
		t.Fatalf("invalid CODE_RUNNER_MODE = %q, want disabled", cfgBad.CodeRunnerMode)
	}

	// Explicit SANDBOX_DB_USER uses its own credentials and never inherits DB_PASSWORD.
	t.Setenv("SANDBOX_DB_USER", "sandbox_ro")
	t.Setenv("SANDBOX_DB_PASSWORD", "ro-secret")
	cfgIso := Load()
	if !cfgIso.SandboxCredentialsIsolated() {
		t.Fatalf("expected SandboxCredentialsIsolated()=true")
	}
	dsn := cfgIso.SandboxDSN("Dnyansons_sandbox")
	if !strings.HasPrefix(dsn, "sandbox_ro:ro-secret@") || strings.Contains(dsn, "app-secret") {
		t.Fatalf("unexpected SandboxDSN: %s", dsn)
	}
	if !strings.Contains(dsn, "multiStatements=false") {
		t.Fatalf("SandboxDSN must disable multiStatements: %s", dsn)
	}

	// If SANDBOX_DB_USER is set without SANDBOX_DB_PASSWORD, it must NOT inherit DB_PASSWORD.
	t.Setenv("SANDBOX_DB_PASSWORD", "")
	cfgNoPass := Load()
	dsnNoPass := cfgNoPass.SandboxDSN("Dnyansons_sandbox")
	if strings.Contains(dsnNoPass, "app-secret") {
		t.Fatalf("SandboxDSN leaked primary DB_PASSWORD: %s", dsnNoPass)
	}
}
