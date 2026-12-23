package config

import "testing"

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/tuitio?sslmode=disable")
	t.Setenv("SOROBAN_RPC_URL", "https://soroban-testnet.stellar.org")
	t.Setenv("REGISTRY_CONTRACT", "C1")
	t.Setenv("ESCROW_CONTRACT", "C2")
}

func TestAuthIsEnabledByDefault(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_ENABLED", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.AuthEnabled {
		t.Error("AuthEnabled = false, want true when AUTH_ENABLED is unset")
	}
	if cfg.AuthMode() != "api-key only" {
		t.Errorf("AuthMode = %q, want %q", cfg.AuthMode(), "api-key only")
	}
}

func TestAuthCanBeDisabledExplicitly(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("AUTH_ENABLED", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AuthEnabled {
		t.Error("AuthEnabled = true, want false when AUTH_ENABLED=false")
	}
	if cfg.AuthMode() != "disabled" {
		t.Errorf("AuthMode = %q, want %q", cfg.AuthMode(), "disabled")
	}
}
