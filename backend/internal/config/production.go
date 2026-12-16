package config

import (
	"errors"
	"net/url"
	"strings"
)

func (c Config) Validate() error {
	if !c.Production {
		return nil
	}
	origin, err := url.Parse(c.CORSOrigin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" || strings.Contains(c.CORSOrigin, "*") {
		return errors.New("one HTTPS origin is required")
	}
	if len(strings.TrimSpace(c.JWTSecret)) < 32 || strings.Contains(c.JWTSecret, "change-me") {
		return errors.New("a strong JWT secret is required")
	}
	if c.MFASecret != "" && (len(strings.TrimSpace(c.MFASecret)) < 32 || c.MFASecret == c.JWTSecret) {
		return errors.New("MFA_SECRET must be independent and at least 32 bytes")
	}
	if c.DatabaseURL == "" {
		return errors.New("production database is required")
	}
	return nil
}
