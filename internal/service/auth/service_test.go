package auth

import (
	"context"
	"testing"
	"time"

	"aidoc-backend/internal/pkg/config"
)

func TestDefaultSecret(t *testing.T) {
	tests := []struct {
		name string
		in   string
		env  string
		want string
	}{
		{name: "prefer explicit", in: "custom", env: "prod", want: "custom"},
		{name: "dev fallback", in: "", env: "dev", want: "aidoc-dev-secret"},
		{name: "prod requires explicit", in: "", env: "prod", want: ""},
	}
	for _, tt := range tests {
		got := defaultSecret(tt.in, tt.env)
		if got != tt.want {
			t.Fatalf("%s: defaultSecret(%q,%q)=%q want %q", tt.name, tt.in, tt.env, got, tt.want)
		}
	}
}

func TestTokenLifecycleWithRevocation(t *testing.T) {
	svc := &Service{
		secret:   "test-secret",
		tokenTTL: time.Minute,
		issuer:   "issuer",
		revoked:  make(map[string]struct{}),
	}
	user := config.AuthUser{Username: "alice", Roles: []string{"user"}}
	token, err := svc.generateToken(user)
	if err != nil {
		t.Fatalf("generateToken err=%v", err)
	}
	parsed, ok := svc.ParseJWT(token)
	if !ok || parsed.Username != user.Username {
		t.Fatalf("ParseJWT unexpected result %+v ok=%v", parsed, ok)
	}

	svc.Logout(context.Background(), token)
	if _, ok := svc.ParseJWT(token); ok {
		t.Fatalf("ParseJWT should fail after revocation")
	}
}
