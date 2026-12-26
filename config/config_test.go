package config

import (
	"testing"

	"github.com/lib/pq"
)

// Guards the defaults-as-registry contract: a key must be in setDefaults to be
// overridable by env var, and the env name is the key with dots replaced by
// underscores.
func TestLoadEnvOverrides(t *testing.T) {
	t.Setenv("DATABASE_HOST", "db")
	t.Setenv("DATABASE_NAME", "go_template")
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("APP_ALLOW_SIGNUP", "true")
	t.Setenv("SEED_ROOT_USER", "seeded@example.com")
	t.Setenv("REDIS_HOST", "redis")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "redis-secret")
	t.Setenv("SESSION_TTL_HOURS", "48")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://a.example,https://b.example")

	if err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	c := Get()

	if c.Database.Host != "db" {
		t.Errorf("Database.Host = %q, want %q", c.Database.Host, "db")
	}
	if c.Database.DBName != "go_template" {
		t.Errorf("Database.DBName = %q, want %q", c.Database.DBName, "go_template")
	}
	if c.App.Environment != "production" {
		t.Errorf("App.Environment = %q, want %q", c.App.Environment, "production")
	}
	if !c.App.AllowSignup {
		t.Error("App.AllowSignup = false, want true")
	}
	if c.Seed.RootUser != "seeded@example.com" {
		t.Errorf("Seed.RootUser = %q, want %q", c.Seed.RootUser, "seeded@example.com")
	}
	if c.Redis.Host != "redis" || c.Redis.Port != 6380 {
		t.Errorf("Redis = %+v, want host redis port 6380", c.Redis)
	}
	if c.Session.TTLHours != 48 {
		t.Errorf("Session.TTLHours = %d, want 48", c.Session.TTLHours)
	}
	want := []string{"https://a.example", "https://b.example"}
	if len(c.Cors.AllowedOrigins) != len(want) {
		t.Fatalf("Cors.AllowedOrigins = %#v, want %#v", c.Cors.AllowedOrigins, want)
	}
	for i, o := range want {
		if c.Cors.AllowedOrigins[i] != o {
			t.Errorf("Cors.AllowedOrigins[%d] = %q, want %q", i, c.Cors.AllowedOrigins[i], o)
		}
	}
}

func TestLoadDefaults(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	c := Get()

	if c.Server.Port != "8080" {
		t.Errorf("Server.Port = %q, want %q", c.Server.Port, "8080")
	}
	if c.App.AllowSignup {
		t.Error("App.AllowSignup = true, want false")
	}
	if c.Redis.Port != 6379 || c.Redis.DB != 0 {
		t.Errorf("Redis = %+v, want port 6379 db 0", c.Redis)
	}
	if c.Session.TTLHours != 24 {
		t.Errorf("Session.TTLHours = %d, want 24", c.Session.TTLHours)
	}
	if c.Session.RememberMeTTLHours != 720 {
		t.Errorf("Session.RememberMeTTLHours = %d, want 720", c.Session.RememberMeTTLHours)
	}
	if c.Seed.RootPassword != "" {
		t.Errorf("Seed.RootPassword = %q, want empty", c.Seed.RootPassword)
	}
}

func TestLoadProductionRejectsEmptyRedisPassword(t *testing.T) {
	t.Setenv("APP_ENVIRONMENT", "production")

	err := Load()

	if err == nil {
		t.Fatal("Load() error = nil, want error for empty redis password in production")
	}
}

func TestLoadProductionAcceptsRedisPassword(t *testing.T) {
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("REDIS_PASSWORD", "redis-secret")

	if err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestLoadRootPassword(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		password    string
		wantErr     bool
	}{
		{"production rejects the old default", "production", "password", true},
		{"production accepts an own password", "production", "own-secret", false},
		{"production accepts no password", "production", "", false},
		{"local accepts the old default", "local", "password", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENVIRONMENT", tt.environment)
			t.Setenv("REDIS_PASSWORD", "redis-secret")
			t.Setenv("SEED_ROOT_PASSWORD", tt.password)

			err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && Get().Seed.RootPassword != tt.password {
				t.Errorf("Seed.RootPassword = %q, want %q", Get().Seed.RootPassword, tt.password)
			}
		})
	}
}

func TestDatabaseConfigDSN(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"plain", "postgres"},
		{"empty", ""},
		{"space", "two words"},
		{"single quote", "it's"},
		{"double quote", `say "hi"`},
		{"backslash", `back\slash`},
		{"trailing backslash", `end\`},
		{"looks like another setting", "x' host='elsewhere"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := DatabaseConfig{Host: "db", Port: "5433", User: "app user", Password: tt.password, DBName: "go-web-template"}

			got, err := pq.NewConfig(c.DSN())
			if err != nil {
				t.Fatalf("pq.NewConfig() error = %v", err)
			}

			if got.Password != tt.password {
				t.Errorf("Password = %q, want %q", got.Password, tt.password)
			}
			if got.Host != "db" || got.Port != 5433 || got.User != "app user" || got.Database != "go-web-template" {
				t.Errorf("host %q, port %d, user %q, database %q do not match the config", got.Host, got.Port, got.User, got.Database)
			}
		})
	}
}
