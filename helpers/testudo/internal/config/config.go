// Package config reads the testudo configuration: keys and addresses are read
// from the environment or from the config file (default ~/.testudo.yaml). The
// whole config file can also be given base64 encoded in the environment
// variable TESTUDO_CONFIG_BASE64.
//
// The config file has shared values at the top level and values for each
// environment in a section of its own:
//
//	MASKINPORTEN_CLIENT_ID: '...'
//	MASKINPORTEN_JWK: '{"kty":"RSA",...}'
//	TOKEN_GENERATOR_USERNAME: '...'
//	TOKEN_GENERATOR_PASSWORD: '...'
//	at23:
//	  API_BASE_URL: 'https://platform.at23.altinn.cloud'
//	  REGISTER_SUBSCRIPTION_KEY: '...'
package config

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Base64Env is the environment variable that can hold the whole config file,
// base64 encoded, instead of a file. That suits a container that gets its
// configuration from a secret as an environment variable, where a YAML file
// with several lines would be awkward.
const Base64Env = "TESTUDO_CONFIG_BASE64"

// fromBase64Env says that Load read the configuration from Base64Env, so
// WithHint names it instead of a file.
var fromBase64Env bool

// Environments are the environments testudo can be used against.
var Environments = []string{"tt02", "at22", "at23", "yt01"}

// DefaultEnv is the environment when --env, or env in the API, is not given.
const DefaultEnv = "at23"

// Load reads the config file at path, or ~/.testudo.yaml when path is empty.
// Without a path it is fine for the file to be missing, since everything can
// also be set as environment variables. A file that exists but cannot be read
// is an error.
//
// The extension of path says the format. A file without one is read as YAML,
// as is a secret that Azure Container Apps mounts as a file, named after the
// secret, which cannot have a dot.
//
// Without a path, a config file in Base64Env is read instead of
// ~/.testudo.yaml. A path that is given wins over Base64Env.
func Load(path string) error {
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.SetEnvPrefix("TESTUDO")
	viper.AutomaticEnv()
	fromBase64Env = false

	if path == "" {
		if encoded := os.Getenv(Base64Env); encoded != "" {
			return loadBase64(encoded)
		}
	}
	if path != "" {
		viper.SetConfigFile(path)
		if filepath.Ext(path) == "" {
			viper.SetConfigType("yaml")
		}
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".testudo")
	}

	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if path != "" || !errors.As(err, &notFound) {
			return fmt.Errorf("read config file: %w", err)
		}
	}
	return nil
}

// loadBase64 reads the YAML config file in encoded, the value of Base64Env.
// White space is left out first, since base64 wraps its output at 76
// characters unless it is given -w 0. The errors do not quote the value.
func loadBase64(encoded string) error {
	data, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(encoded), ""))
	if err != nil {
		return fmt.Errorf("decode %s: %w", Base64Env, err)
	}
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("read the config file in %s: %w", Base64Env, err)
	}
	fromBase64Env = true
	return nil
}

// For returns a lookup for env. A value is taken from the environment variable
// with the same name, then from the section for env in the config file, then
// from the top level of the config file. An empty env skips the section.
func For(env string) func(string) string {
	return func(k string) string {
		if v, ok := os.LookupEnv(k); ok {
			return v
		}
		if env != "" {
			if v := viper.GetString(env + "." + k); v != "" {
				return v
			}
		}
		return viper.GetString(k)
	}
}

// WithHint adds where the value can be set, when the configuration is missing
// something.
func WithHint(err error) error {
	where := viper.ConfigFileUsed()
	switch {
	case fromBase64Env:
		where = "the config file in " + Base64Env
	case where == "":
		where = "~/.testudo.yaml"
	}
	return fmt.Errorf("%w (set it in %s or as an environment variable)", err, where)
}
