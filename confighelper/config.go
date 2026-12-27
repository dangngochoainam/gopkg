package confighelper

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

var (
	validate   = newValidator()
	sliceIndex = regexp.MustCompile(`\[[^\]]*\]`)
)

func newValidator() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(f reflect.StructField) string { return f.Tag.Get("mapstructure") })
	return v
}

// Load fills configMap, a pointer to a struct, from the YAML defaults, then from
// environment variables, and checks its `validate` tags. A nested key maps to an
// env var with "__": database_postgres.host is DATABASE_POSTGRES__HOST. A .env
// file in the working directory is read if there is one; real env vars win.
//
// The error lists every invalid key by env var name and never contains a value.
func Load(configMap any, defaultConfig []byte) error {
	// The parser error quotes the offending line, which may hold a secret.
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.New("confighelper: cannot read .env: file is unreadable or malformed")
	}

	// ExperimentalBindStruct makes Unmarshal see env vars that have no YAML
	// default. Without it a required secret set only in env is ignored.
	v := viper.NewWithOptions(
		viper.ExperimentalBindStruct(),
		viper.EnvKeyReplacer(strings.NewReplacer(".", "__")),
	)
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(defaultConfig)); err != nil {
		return fmt.Errorf("confighelper: read default config: %w", err)
	}
	v.AutomaticEnv()

	decodeErr := v.Unmarshal(configMap)
	return report(decodeErr, validate.Struct(configMap))
}

// report merges decode and validation errors into one error with a line per env
// var. The original errors are dropped because they may quote a value.
func report(decodeErr, validateErr error) error {
	var lines []string
	seen := map[string]bool{}
	add := func(key, problem string) {
		name := envName(key)
		if !seen[name] {
			seen[name] = true
			lines = append(lines, fmt.Sprintf("\n  - %s: %s", name, problem))
		}
	}

	decodeKeys := decodeErrorKeys(decodeErr)
	if decodeErr != nil && len(decodeKeys) == 0 {
		return errors.New("confighelper: cannot decode config")
	}
	for _, key := range decodeKeys {
		add(key, "invalid format")
	}

	var fieldErrs validator.ValidationErrors
	if validateErr != nil && !errors.As(validateErr, &fieldErrs) {
		return errors.New("confighelper: config must be a pointer to a struct")
	}
	for _, fe := range fieldErrs {
		_, key, _ := strings.Cut(fe.Namespace(), ".") // drop the root struct name
		problem := fe.Tag()
		if fe.Param() != "" {
			problem += "=" + fe.Param()
		}
		add(key, problem)
	}

	if len(lines) == 0 {
		return nil
	}
	return errors.New("invalid config:" + strings.Join(lines, ""))
}

// decodeErrorKeys returns the key of every mapstructure.DecodeError in the tree.
func decodeErrorKeys(err error) []string {
	switch e := err.(type) {
	case *mapstructure.DecodeError:
		return []string{e.Name()}
	case interface{ Unwrap() []error }:
		var keys []string
		for _, sub := range e.Unwrap() {
			keys = append(keys, decodeErrorKeys(sub)...)
		}
		return keys
	case interface{ Unwrap() error }:
		return decodeErrorKeys(e.Unwrap())
	}
	return nil
}

func envName(key string) string {
	return strings.ToUpper(strings.ReplaceAll(sliceIndex.ReplaceAllString(key, ""), ".", "__"))
}
