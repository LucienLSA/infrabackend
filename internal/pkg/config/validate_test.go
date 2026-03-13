package config

import "testing"

func TestValidateRequiresHostAndPort(t *testing.T) {
	cfg := &Config{
		App: AppConfig{Env: "dev"},
		HTTP: HTTPConfig{
			Host: "",
			Port: 0,
		},
	}
	if err := validate(cfg); err == nil {
		t.Fatalf("expected validation to fail when host/port missing")
	}
}

func TestValidateProdRequiresSecrets(t *testing.T) {
	cfg := &Config{
		App: AppConfig{Env: "prod"},
		HTTP: HTTPConfig{
			Host: "0.0.0.0",
			Port: 3000,
		},
		Auth: AuthConfig{Secret: "change-me"},
		Database: DatabaseConfig{
			DSN: "",
		},
	}
	if err := validate(cfg); err == nil {
		t.Fatalf("expected validation to enforce secret and dsn in prod")
	}

	cfg.Auth.Secret = "strong-secret"
	cfg.Database.DSN = "user:pwd@tcp(localhost:3306)/aidoc"
	if err := validate(cfg); err != nil {
		t.Fatalf("unexpected error after setting required prod secrets: %v", err)
	}
}
