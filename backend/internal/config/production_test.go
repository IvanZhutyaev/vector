package config

import (
	"strings"
	"testing"
)

func TestProduction(t *testing.T) {
	c := Config{Production: true, CORSOrigin: "https://vector.example.org", JWTSecret: strings.Repeat("x", 64), DatabaseURL: "postgres://vector_app@postgres/vector"}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Config){func(c *Config) { c.JWTSecret = "" }, func(c *Config) { c.DatabaseURL = "" }, func(c *Config) { c.CORSOrigin = "*" }, func(c *Config) { c.CORSOrigin = "http://example.org" }} {
		bad := c
		change(&bad)
		if bad.Validate() == nil {
			t.Fatal("unsafe config accepted")
		}
	}
}
