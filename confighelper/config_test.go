package confighelper

import (
	"os"
	"strings"
	"testing"
	"time"
)

type testConfig struct {
	LogLevel string        `mapstructure:"log_level" validate:"oneof=debug info"`
	Timeout  time.Duration `mapstructure:"timeout" validate:"gt=0"`
	Origins  []string      `mapstructure:"origins" validate:"required,dive,http_url"`
	DB       struct {
		Port          uint32 `mapstructure:"port" validate:"required,port"`
		Password      Secret `mapstructure:"password" validate:"required"`
		AutoMigration bool   `mapstructure:"auto_migration"`
	} `mapstructure:"db"`
}

var testDefaults = []byte("log_level: info\ntimeout: 5s\n")

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ORIGINS", "http://a.test,http://b.test")
	t.Setenv("DB__PORT", "5432")
	t.Setenv("DB__PASSWORD", sentinel)
}

func TestLoadReadsEnvWithoutYAMLDefault(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DB__AUTO_MIGRATION", "true")

	cfg := &testConfig{}
	if err := Load(cfg, testDefaults); err != nil {
		t.Fatal(err)
	}
	if cfg.DB.Password.Reveal() != sentinel || !cfg.DB.AutoMigration || cfg.DB.Port != 5432 || len(cfg.Origins) != 2 {
		t.Errorf("env not applied: %+v", cfg)
	}
	if cfg.LogLevel != "info" || cfg.Timeout != 5*time.Second {
		t.Errorf("defaults not applied: %+v", cfg)
	}
}

func TestLoadEnvOverridesYAMLDefault(t *testing.T) {
	setValidEnv(t)
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("TIMEOUT", "9s")

	cfg := &testConfig{}
	if err := Load(cfg, testDefaults); err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "debug" || cfg.Timeout != 9*time.Second {
		t.Errorf("env did not override defaults: %+v", cfg)
	}
}

func TestLoadReportsEveryInvalidKeyOnceWithoutValues(t *testing.T) {
	t.Setenv("LOG_LEVEL", sentinel)
	t.Setenv("TIMEOUT", sentinel)
	t.Setenv("ORIGINS", "http://a.test,"+sentinel+",*")
	t.Setenv("DB__PORT", sentinel)
	t.Setenv("DB__PASSWORD", "")

	err := Load(&testConfig{}, testDefaults)
	if err == nil {
		t.Fatal("want an error")
	}
	got := err.Error()
	for _, line := range []string{
		"DB__PORT: invalid format",
		"TIMEOUT: invalid format",
		"LOG_LEVEL: oneof=debug info",
		"ORIGINS: http_url",
		"DB__PASSWORD: required",
	} {
		if strings.Count(got, "\n  - "+line) != 1 {
			t.Errorf("want %q exactly once in:\n%s", line, got)
		}
	}
	if n := strings.Count(got, "\n"); n != 5 {
		t.Errorf("want 5 problems, got %d:\n%s", n, got)
	}
	if strings.Contains(got, sentinel) {
		t.Errorf("error contains a value:\n%s", got)
	}
}

func TestLoadDoesNotQuoteAMalformedDotEnv(t *testing.T) {
	setValidEnv(t)
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".env", []byte("A=1\n"+sentinel+" broken\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := Load(&testConfig{}, testDefaults)
	if err == nil {
		t.Fatal("want an error")
	}
	if strings.Contains(err.Error(), sentinel) {
		t.Errorf("error quotes the file: %v", err)
	}
}
