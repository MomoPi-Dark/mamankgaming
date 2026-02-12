package configs

import (
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/MomoPi-Dark/boilerplate/pkg/logger"
	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

var (
	Cfg AppConfig
	log = logger.NewLogger(&logger.LoggerConfig{
		TimeFormat:  logger.DateTime,
		Prefix:      "config",
		PrefixColor: color.FgCyan,
	})
)

type EnvDecoder interface {
	UnmarshalEnv(string) error
}

func Load() AppConfig {
	_ = godotenv.Load()
	loadStruct(&Cfg, "")
	Cfg.Validate()
	return Cfg
}

func loadStruct(target any, prefix string) {
	v := reflect.ValueOf(target).Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldVal := v.Field(i)

		envTag := field.Tag.Get("env")
		if envTag == "" {
			continue
		}

		if isStructField(fieldVal) {
			structPrefix := prefix + envTag + "."
			switch fieldVal.Kind() {
			case reflect.Struct:
				if fieldVal.CanAddr() {
					loadStruct(fieldVal.Addr().Interface(), structPrefix)
				} else {
					log.Fatalf(nil, "ENV %s cannot address nested struct", structPrefix)
				}
			case reflect.Pointer:
				if fieldVal.Type().Elem().Kind() != reflect.Struct {
					log.Fatalf(nil, "ENV %s must be struct pointer", structPrefix)
				}
				if fieldVal.IsNil() {
					fieldVal.Set(reflect.New(fieldVal.Type().Elem()))
				}
				loadStruct(fieldVal.Interface(), structPrefix)
			default:
				log.Fatalf(nil, "ENV %s must be struct or struct pointer", structPrefix)
			}
			continue
		}

		parts := strings.Split(envTag, ",")
		key := prefix + parts[0]
		required := slices.Contains(parts, "required")

		defaultVal := ""
		for _, p := range parts {
			if after, ok := strings.CutPrefix(p, "default="); ok {
				defaultVal = after
			}
		}

		val := os.Getenv(key)
		if val == "" {
			if defaultVal != "" {
				val = defaultVal
			} else if required {
				log.Fatalf(nil, "ENV %s is required but not set", key)
			} else {
				continue
			}
		}

		if fieldVal.CanAddr() {
			if decoder, ok := fieldVal.Addr().Interface().(EnvDecoder); ok {
				if err := decoder.UnmarshalEnv(val); err != nil {
					log.Fatalf(err, "ENV %s failed to decode", key)
				}
				continue
			}
		}

		switch field.Type.Kind() {

		case reflect.String:
			fieldVal.SetString(val)

		case reflect.Int:
			n, err := strconv.Atoi(val)
			if err != nil {
				log.Fatalf(err, "ENV %s must be int, got %s", key, val)
			}
			fieldVal.SetInt(int64(n))

		case reflect.Int64:
			// time.Duration support
			if field.Type == reflect.TypeOf(time.Duration(0)) {
				d, err := time.ParseDuration(val)
				if err != nil {
					log.Fatalf(err, "ENV %s must be duration (e.g. 5s, 1m)", key)
				}
				fieldVal.SetInt(int64(d))
			} else {
				n, err := strconv.ParseInt(val, 10, 64)
				if err != nil {
					log.Fatalf(err, "ENV %s must be int64, got %s", key, val)
				}
				fieldVal.SetInt(n)
			}

		case reflect.Bool:
			fieldVal.SetBool(parseBool(val))

		case reflect.Float32, reflect.Float64:
			bitSize := field.Type.Bits()
			f, err := strconv.ParseFloat(val, bitSize)
			if err != nil {
				log.Fatalf(err, "ENV %s must be float, got %s", key, val)
			}
			fieldVal.SetFloat(f)

		case reflect.Slice:
			parseSlice(fieldVal, field, key, val)

		case reflect.Map:
			parseMap(fieldVal, field, key, val)

		default:
			log.Fatalf(nil, "ENV %s has unsupported type %s", key, field.Type)
		}
	}
}

/*
	Helpers
*/

func parseBool(v string) bool {
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func parseSlice(fieldVal reflect.Value, field reflect.StructField, key, val string) {
	parts := strings.FieldsFunc(val, func(r rune) bool {
		return r == ',' || r == ';'
	})

	elemKind := field.Type.Elem().Kind()
	slice := reflect.MakeSlice(field.Type, len(parts), len(parts))

	for i, p := range parts {
		p = strings.TrimSpace(p)

		var elem reflect.Value

		switch elemKind {
		case reflect.String:
			elem = reflect.ValueOf(p)

		case reflect.Int:
			n, err := strconv.Atoi(p)
			if err != nil {
				log.Fatalf(err, "ENV %s[%d] must be int", key, i)
			}
			elem = reflect.ValueOf(n)

		case reflect.Bool:
			elem = reflect.ValueOf(parseBool(p))

		case reflect.Float32:
			f, err := strconv.ParseFloat(p, 32)
			if err != nil {
				log.Fatalf(err, "ENV %s[%d] must be float32", key, i)
			}
			elem = reflect.ValueOf(float32(f))

		case reflect.Float64:
			f, err := strconv.ParseFloat(p, 64)
			if err != nil {
				log.Fatalf(err, "ENV %s[%d] must be float64", key, i)
			}
			elem = reflect.ValueOf(f)

		default:
			log.Fatalf(nil, "ENV %s slice has unsupported element type %s", key, elemKind)
		}

		slice.Index(i).Set(elem.Convert(field.Type.Elem()))
	}

	fieldVal.Set(slice)
}

func parseMap(fieldVal reflect.Value, field reflect.StructField, key, val string) {
	if field.Type.Key().Kind() != reflect.String || field.Type.Elem().Kind() != reflect.String {
		log.Fatalf(nil, "ENV %s only supports map[string]string", key)
	}

	m := reflect.MakeMap(field.Type)
	pairs := strings.FieldsFunc(val, func(r rune) bool {
		return r == ',' || r == ';'
	})

	for _, pair := range pairs {
		k, v, ok := strings.Cut(pair, ":")
		if !ok {
			log.Fatalf(nil, "ENV %s invalid map format, expected key:value", key)
		}
		m.SetMapIndex(
			reflect.ValueOf(strings.TrimSpace(k)),
			reflect.ValueOf(strings.TrimSpace(v)),
		)
	}

	fieldVal.Set(m)
}

func isStructField(fieldVal reflect.Value) bool {
	switch fieldVal.Kind() {
	case reflect.Struct:
		return true
	case reflect.Pointer:
		return fieldVal.Type().Elem().Kind() == reflect.Struct
	default:
		return false
	}
}
