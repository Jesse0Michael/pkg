package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/alexflint/go-scalar"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

type options struct {
	prefix string
	files  []string
}

// Option configures the New function.
type Option func(*options)

// WithPrefix sets the envconfig prefix for env var resolution.
func WithPrefix(prefix string) Option {
	return func(o *options) {
		o.prefix = prefix
	}
}

// WithFile adds a config file to be loaded. Files are applied in order,
// so later files override earlier ones. Supports JSON and YAML.
// Files that don't exist are silently skipped.
func WithFile(path string) Option {
	return func(o *options) {
		o.files = append(o.files, path)
	}
}

// Initializer can be implemented by config structs to set dynamic initial values
// before other sources (env vars, files, CLI args) are applied.
type Initializer interface {
	Init()
}

// New creates a config of type T by layering sources in order:
// init < struct tag defaults + env vars < files (in order) < CLI args.
func New[T any](opts ...Option) (T, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	var cfg T
	if d, ok := any(&cfg).(Initializer); ok {
		d.Init()
	}

	if err := envconfig.Process(o.prefix, &cfg); err != nil {
		return cfg, fmt.Errorf("failed to process env config: %w", err)
	}

	for _, path := range o.files {
		if err := loadFile(path, &cfg); err != nil {
			return cfg, fmt.Errorf("failed to load config file %s: %w", path, err)
		}
	}

	if err := parseArgs(os.Args[1:], &cfg); err != nil {
		return cfg, fmt.Errorf("failed to parse CLI args: %w", err)
	}

	return cfg, nil
}

func parseArgs(args []string, cfg any) error {
	flags := pflag.NewFlagSet("config", pflag.ContinueOnError)
	// The application owns the command line: its own flags and subcommands are
	// skipped, and New never prints usage.
	flags.ParseErrorsAllowlist.UnknownFlagsHandling = pflag.IgnoreUnknownFlag
	flags.Usage = func() {}

	if err := addArgFlags(flags, reflect.ValueOf(cfg).Elem()); err != nil {
		return err
	}
	return flags.Parse(args)
}

// addArgFlags registers a flag for every field tagged `arg:"--name"` or
// `arg:"--name,-n"`, searching embedded structs and untagged struct fields.
func addArgFlags(flags *pflag.FlagSet, v reflect.Value) error {
	for i := range v.NumField() {
		field := v.Type().Field(i)
		value := v.Field(i)

		tag, tagged := field.Tag.Lookup("arg")
		if tag == "-" {
			continue
		}
		if !tagged {
			// Exported fields of an unexported embedded struct are still settable.
			if value.Kind() == reflect.Struct && (field.IsExported() || field.Anonymous) {
				if err := addArgFlags(flags, value); err != nil {
					return err
				}
			}
			continue
		}
		if !value.CanSet() {
			return fmt.Errorf("field %s has an arg tag but is unexported", field.Name)
		}

		var long, short string
		for part := range strings.SplitSeq(tag, ",") {
			part = strings.TrimSpace(part)
			switch {
			case len(part) > 2 && strings.HasPrefix(part, "--"):
				long = part[2:]
			case len(part) == 2 && part[0] == '-' && part[1] != '-':
				short = part[1:]
			default:
				return fmt.Errorf(`field %s has arg tag %q, want "--name" or "--name,-n"`, field.Name, tag)
			}
		}
		if long == "" {
			return fmt.Errorf(`field %s has arg tag %q, want "--name" or "--name,-n"`, field.Name, tag)
		}
		if !isArgType(field.Type) {
			return fmt.Errorf("field %s has an arg tag but a flag cannot set its type %s", field.Name, field.Type)
		}
		if flags.Lookup(long) != nil {
			return fmt.Errorf("flag --%s is on more than one field", long)
		}
		if short != "" && flags.ShorthandLookup(short) != nil {
			return fmt.Errorf("flag -%s is on more than one field", short)
		}

		flag := flags.VarPF(&argValue{field: value}, long, short, "")
		boolType := field.Type
		if boolType.Kind() == reflect.Pointer {
			boolType = boolType.Elem()
		}
		if boolType.Kind() == reflect.Bool {
			// A bare --name sets true; --name=false still sets false.
			flag.NoOptDefVal = "true"
		}
	}
	return nil
}

// isArgType reports whether a flag can set a field of type t: a scalar, or a slice or map of scalars.
func isArgType(t reflect.Type) bool {
	switch {
	case scalar.CanParse(t):
		return true
	case t.Kind() == reflect.Slice:
		return scalar.CanParse(t.Elem())
	case t.Kind() == reflect.Map:
		return scalar.CanParse(t.Key()) && scalar.CanParse(t.Elem())
	default:
		return false
	}
}

// argValue sets a config field from a flag. The first flag replaces a slice loaded by
// earlier sources and repeats append to it; each map flag adds one key=value pair.
type argValue struct {
	field reflect.Value
	set   bool
}

func (a *argValue) String() string {
	return fmt.Sprint(a.field.Interface())
}

func (a *argValue) Type() string {
	return a.field.Type().String()
}

func (a *argValue) Set(s string) error {
	t := a.field.Type()
	switch {
	case scalar.CanParse(t):
		if err := scalar.ParseValue(a.field, s); err != nil {
			return err
		}
	case t.Kind() == reflect.Slice:
		elem := reflect.New(t.Elem()).Elem()
		if err := scalar.ParseValue(elem, s); err != nil {
			return err
		}
		if !a.set {
			a.field.SetZero()
		}
		a.field.Set(reflect.Append(a.field, elem))
	case t.Kind() == reflect.Map:
		k, v, ok := strings.Cut(s, "=")
		if !ok {
			return fmt.Errorf("%q is not a key=value pair", s)
		}
		key := reflect.New(t.Key()).Elem()
		if err := scalar.ParseValue(key, k); err != nil {
			return err
		}
		val := reflect.New(t.Elem()).Elem()
		if err := scalar.ParseValue(val, v); err != nil {
			return err
		}
		if a.field.IsNil() {
			a.field.Set(reflect.MakeMap(t))
		}
		a.field.SetMapIndex(key, val)
	}
	a.set = true
	return nil
}

func loadFile(path string, cfg any) error {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	ext := filepath.Ext(path)
	switch ext {
	case ".json":
		return json.Unmarshal(data, cfg)
	case ".yaml", ".yml":
		return yaml.Unmarshal(data, cfg)
	default:
		return fmt.Errorf("unsupported config file format: %s", ext)
	}
}

// Process loads environment variables from .env files in the specified directory
// and then processes the environment variables into the provided configuration struct
func Process(envDir string, cfg interface{}) error {
	if err := LoadEnv(envDir); err != nil {
		return err
	}

	return envconfig.Process("", cfg)
}

// LoadEnv loads environment variables from .env files in the specified directory
func LoadEnv(envDir string) error {
	if envDir != "" {
		files, err := os.ReadDir(envDir)
		if err != nil {
			return err
		}
		for i := range files {
			f := files[i]

			fullFilePath := filepath.Join(envDir, f.Name())
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".env") {
				continue
			}

			if err := godotenv.Load(fullFilePath); err != nil {
				return err
			}
		}
	}
	return nil
}
