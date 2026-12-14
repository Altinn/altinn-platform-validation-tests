package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestFor(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(strings.NewReader(`
SHARED: from-top-level
OVERRIDDEN: from-top-level
at23:
  OVERRIDDEN: from-at23
  API_BASE_URL: https://platform.at23.altinn.cloud
`)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FROM_SHELL", "shell")
	t.Setenv("SHARED", "shell-wins")

	lookup := For("at23")
	for k, want := range map[string]string{
		"SHARED": "shell-wins", "OVERRIDDEN": "from-at23",
		"API_BASE_URL": "https://platform.at23.altinn.cloud", "FROM_SHELL": "shell",
		"DOES_NOT_EXIST": "",
	} {
		if got := lookup(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	// Without an environment only the top level is used.
	if got := For("")("OVERRIDDEN"); got != "from-top-level" {
		t.Errorf("without environment: OVERRIDDEN = %q", got)
	}
}

func TestLoad(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	path := filepath.Join(t.TempDir(), "testudo.yaml")
	if err := os.WriteFile(path, []byte("MASKINPORTEN_CLIENT_ID: from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if got := For("")("MASKINPORTEN_CLIENT_ID"); got != "from-file" {
		t.Errorf("MASKINPORTEN_CLIENT_ID = %q", got)
	}
	if !strings.Contains(WithHint(os.ErrNotExist).Error(), path) {
		t.Errorf("hint = %v", WithHint(os.ErrNotExist))
	}

	// A file without an extension is YAML.
	viper.Reset()
	path = filepath.Join(t.TempDir(), "testudo-config")
	if err := os.WriteFile(path, []byte("at23:\n  API_BASE_URL: from-file-without-extension\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if got := For("at23")("API_BASE_URL"); got != "from-file-without-extension" {
		t.Errorf("API_BASE_URL = %q", got)
	}

	// A file that is given must exist.
	viper.Reset()
	if err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml")); err == nil {
		t.Error("expected an error when the file is missing")
	}
}

func TestLoadBase64(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	config := "MASKINPORTEN_CLIENT_ID: from-env\n" +
		"at23:\n" +
		"  API_BASE_URL: https://platform.at23.altinn.cloud\n" +
		"  REGISTER_SUBSCRIPTION_KEY: '" + strings.Repeat("k", 100) + "'\n"
	// Wrapped at 76 characters, as base64 prints it without -w 0.
	encoded := base64.StdEncoding.EncodeToString([]byte(config))
	var wrapped strings.Builder
	for len(encoded) > 76 {
		wrapped.WriteString(encoded[:76] + "\n")
		encoded = encoded[76:]
	}
	wrapped.WriteString(encoded + "\n")
	t.Setenv(Base64Env, wrapped.String())

	if err := Load(""); err != nil {
		t.Fatal(err)
	}
	lookup := For("at23")
	for k, want := range map[string]string{
		"MASKINPORTEN_CLIENT_ID":    "from-env",
		"API_BASE_URL":              "https://platform.at23.altinn.cloud",
		"REGISTER_SUBSCRIPTION_KEY": strings.Repeat("k", 100),
	} {
		if got := lookup(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if hint := WithHint(os.ErrNotExist).Error(); !strings.Contains(hint, Base64Env) {
		t.Errorf("hint = %v", hint)
	}

	// A file given with --config wins over the environment variable.
	viper.Reset()
	path := filepath.Join(t.TempDir(), "testudo.yaml")
	if err := os.WriteFile(path, []byte("MASKINPORTEN_CLIENT_ID: from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if got := For("")("MASKINPORTEN_CLIENT_ID"); got != "from-file" {
		t.Errorf("with --config: MASKINPORTEN_CLIENT_ID = %q", got)
	}
	if hint := WithHint(os.ErrNotExist).Error(); !strings.Contains(hint, path) || strings.Contains(hint, Base64Env) {
		t.Errorf("with --config: hint = %v", hint)
	}

	// An empty environment variable is not used, so ~/.testudo.yaml is read.
	viper.Reset()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.WriteFile(filepath.Join(home, ".testudo.yaml"), []byte("MASKINPORTEN_CLIENT_ID: from-home\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(Base64Env, "")
	if err := Load(""); err != nil {
		t.Fatal(err)
	}
	if got := For("")("MASKINPORTEN_CLIENT_ID"); got != "from-home" {
		t.Errorf("with an empty %s: MASKINPORTEN_CLIENT_ID = %q", Base64Env, got)
	}

	// Neither base64 that cannot be decoded nor YAML that cannot be read is
	// accepted, and the error quotes neither the value nor the YAML in it.
	for name, value := range map[string]string{
		"not base64": "not base64 secret!",
		"not YAML":   base64.StdEncoding.EncodeToString([]byte("secret: [unclosed")),
	} {
		viper.Reset()
		t.Setenv(Base64Env, value)
		err := Load("")
		if err == nil {
			t.Errorf("%s: expected an error", name)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, Base64Env) {
			t.Errorf("%s: the error does not name %s: %v", name, Base64Env, err)
		}
		if strings.Contains(msg, value) || strings.Contains(msg, "secret") {
			t.Errorf("%s: the error quotes the value: %v", name, err)
		}
	}
}
