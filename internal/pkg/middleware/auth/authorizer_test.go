package authmw

import (
	"testing"

	"aidoc-backend/internal/pkg/config"
)

func TestMatchPath(t *testing.T) {
	if !matchPath("/api/v1/resource", "/api/v1/resource") {
		t.Fatalf("exact path should match")
	}
	if !matchPath("/api/v1/*", "/api/v1/anything/here") {
		t.Fatalf("wildcard prefix should match")
	}
	if matchPath("/api/v2/*", "/api/v1/res") {
		t.Fatalf("non matching prefix should not match")
	}
}

func TestMatchMethod(t *testing.T) {
	if !matchMethod("*", "GET") {
		t.Fatalf("wildcard method expected to match")
	}
	if !matchMethod("get", "GET") {
		t.Fatalf("case-insensitive method should match")
	}
	if matchMethod("POST", "GET") {
		t.Fatalf("mismatched methods should not match")
	}
}

func TestIsPublic(t *testing.T) {
	routes := []config.AuthPublicRoute{
		{Method: "GET", Path: "/health"},
		{Method: "*", Path: "/open/*"},
	}
	if !isPublic(routes, "/health", "GET") {
		t.Fatalf("expected /health GET to be public")
	}
	if !isPublic(routes, "/open/any", "POST") {
		t.Fatalf("expected wildcard path to be public")
	}
	if isPublic(routes, "/secure", "GET") {
		t.Fatalf("unexpected public match")
	}
}

func TestAuthorized(t *testing.T) {
	rules := []config.AuthPolicyRule{
		{Method: "GET", Path: "/res", RequiredRoles: []string{"reader"}},
		{Method: "POST", Path: "/res", RequiredRoles: []string{"writer"}},
	}
	if !authorized(rules, "/res", "GET", []string{"admin"}) {
		t.Fatalf("admin should bypass checks")
	}
	if !authorized(rules, "/res", "GET", []string{"reader"}) {
		t.Fatalf("reader should be authorized for GET")
	}
	if authorized(rules, "/res", "POST", []string{"reader"}) {
		t.Fatalf("reader should not be authorized for POST")
	}
	if authorized(nil, "/res", "GET", []string{"reader"}) {
		t.Fatalf("no rules should not authorize")
	}
}
