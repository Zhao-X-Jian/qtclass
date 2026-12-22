package config

import "testing"

func TestAuthJWKSDefaultsToAuthBase(t *testing.T) {
	c := &Config{APIBaseURL: "https://api.example.com"}
	if got, want := c.AuthJWKS(), "https://api.example.com/qtcloud-auth/jwks"; got != want {
		t.Fatalf("AuthJWKS = %q, want %q", got, want)
	}
}

func TestAuthJWKSOverride(t *testing.T) {
	c := &Config{APIBaseURL: "https://api.example.com", AuthJWKSURL: "https://auth.example.com/jwks"}
	if got := c.AuthJWKS(); got != "https://auth.example.com/jwks" {
		t.Fatalf("AuthJWKS = %q", got)
	}
}
