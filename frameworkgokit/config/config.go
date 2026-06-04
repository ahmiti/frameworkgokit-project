package config

import (
    "fmt"
    "os"
    "reflect"
    "strings"

    "github.com/go-playground/validator/v10"
    "gopkg.in/yaml.v3"
)

var validate = validator.New()

type Loader struct {
    configDir string
}

func NewLoader(configDir string) *Loader {
    return &Loader{configDir: configDir}
}

func (l *Loader) Load(cfg interface{}) error {
    // Load config/config.yaml
    if err := l.loadYAML("config.yaml", cfg); err != nil && !os.IsNotExist(err) {
        return err
    }

    // Load config/config.local.yaml (gitignored)
    if err := l.loadYAML("config.local.yaml", cfg); err != nil && !os.IsNotExist(err) {
        return err
    }

    // Override with environment variables
    if err := l.loadEnv(cfg); err != nil {
        return err
    }

    // Validate
    if err := validate.Struct(cfg); err != nil {
        return fmt.Errorf("config validation failed: %w", err)
    }

    return nil
}

func (l *Loader) loadYAML(filename string, cfg interface{}) error {
    path := l.configDir + "/" + filename
    data, err := os.ReadFile(path)
    if err != nil {
        return err
    }
    return yaml.Unmarshal(data, cfg)
}

func (l *Loader) loadEnv(cfg interface{}) error {
    val := reflect.ValueOf(cfg).Elem()
    typ := val.Type()

    for i := 0; i < val.NumField(); i++ {
        field := typ.Field(i)
        fieldVal := val.Field(i)

        // Build env var name: nested.field -> NESTED_FIELD
        envName := strings.ToUpper(strings.ReplaceAll(field.Name, ".", "_"))
        if envVal := os.Getenv(envName); envVal != "" {
            if fieldVal.CanSet() {
                switch fieldVal.Kind() {
                case reflect.String:
                    fieldVal.SetString(envVal)
                case reflect.Int:
                    var intVal int64
                    fmt.Sscanf(envVal, "%d", &intVal)
                    fieldVal.SetInt(intVal)
                case reflect.Bool:
                    fieldVal.SetBool(envVal == "true" || envVal == "1")
                }
            }
        }
    }
    return nil
}
