package config_test

import (
	"testing"

	"github.com/andreiavrammsd/config"
)

func TestWithFieldTag(t *testing.T) {
	type settings struct {
		Username string `env:"OLD_LOGIN" app:"LOGIN" json:"user"`
		Server   struct {
			Port int `app:"REDIS_PORT"`
		}
	}

	t.Setenv("OLD_LOGIN", "original")
	t.Setenv("LOGIN", "custom")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("SERVER_PORT", "6378")

	standard := config.New()
	custom := config.New(config.WithFieldTag("app"))

	var fromEnv settings
	if err := custom.FromEnv(&fromEnv); err != nil {
		t.Fatal(err)
	}
	if fromEnv.Username != "custom" || fromEnv.Server.Port != 6380 {
		t.Fatalf("unexpected environment values: %+v", fromEnv)
	}

	for _, source := range []config.Config{standard, config.New(config.WithFieldTag(""))} {
		var original settings
		if err := source.FromEnv(&original); err != nil {
			t.Fatal(err)
		}
		if original.Username != "original" || original.Server.Port != 6378 {
			t.Errorf("unexpected default tag values: %+v", original)
		}
	}

	var fromFile settings
	if err := custom.FromFile(&fromFile, testdataFile); err != nil {
		t.Fatal(err)
	}
	if fromFile.Server.Port != 6379 {
		t.Errorf("unexpected nested port: %d", fromFile.Server.Port)
	}

	var fromBytes struct {
		Username string `env:"OLD_LOGIN"`

		Zone string `default:"local"`
	}
	if err := custom.FromBytes(&fromBytes, []byte("OLD_LOGIN=ignored\nUSERNAME=fallback")); err != nil {
		t.Fatal(err)
	}
	if fromBytes.Username != "fallback" || fromBytes.Zone != "local" {
		t.Errorf("unexpected fallback values: %+v", fromBytes)
	}

	var fromJSON settings
	if err := custom.FromJSON(&fromJSON, []byte(`{"user":"json-name","LOGIN":"ignored"}`)); err != nil {
		t.Fatal(err)
	}
	if fromJSON.Username != "json-name" {
		t.Errorf("unexpected JSON value: %q", fromJSON.Username)
	}
}
