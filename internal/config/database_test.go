package config

import (
	"net"
	"net/url"
	"testing"
	"time"
)

func TestConnectionStringEscapesPostgresCredentialsAndIPv6Host(t *testing.T) {
	cfg := DatabaseConfig{
		Host:           "2001:db8::1",
		Port:           "5432",
		User:           "user@example.edu",
		Password:       "p@ss:/?&word",
		Name:           "campus core",
		SSLMode:        "verify-full",
		ConnectTimeout: 1500 * time.Millisecond,
	}

	parsed, err := url.Parse(cfg.ConnectionString())
	if err != nil {
		t.Fatalf("parse connection URL: %v", err)
	}
	username := parsed.User.Username()
	password, ok := parsed.User.Password()
	if username != cfg.User || !ok || password != cfg.Password {
		t.Fatalf("connection URL credentials were not preserved")
	}
	if parsed.Host != net.JoinHostPort(cfg.Host, cfg.Port) {
		t.Fatalf("connection URL host = %q, want %q", parsed.Host, net.JoinHostPort(cfg.Host, cfg.Port))
	}
	if parsed.Path != "/"+cfg.Name {
		t.Fatalf("connection URL database = %q, want %q", parsed.Path, "/"+cfg.Name)
	}
	if parsed.Query().Get("sslmode") != cfg.SSLMode {
		t.Fatalf("connection URL sslmode = %q, want %q", parsed.Query().Get("sslmode"), cfg.SSLMode)
	}
	if parsed.Query().Get("connect_timeout") != "2" {
		t.Fatalf("connection URL connect_timeout = %q, want 2", parsed.Query().Get("connect_timeout"))
	}
}
