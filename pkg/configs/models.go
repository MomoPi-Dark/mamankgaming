package configs

import (
	"fmt"
	"slices"
	"time"
)

type HttpConfig struct {
	Host string `env:"HOST,required"`
	Port int    `env:"PORT,required"`
}

type PostgresConfig struct {
	Host           string `env:"HOST,required"`
	Port           int    `env:"PORT,required"`
	Username       string `env:"USERNAME,required"`
	Password       string `env:"PASSWORD,required"`
	Database       string `env:"DATABASE,required"`
	SSLMode        string `env:"SSLMODE,default=disable"`
	ConnectTimeout int    `env:"CONNECT_TIMEOUT,default=5"`
}

type RedisConfig struct {
	Host     string `env:"HOST,required"`
	Port     int    `env:"PORT,required"`
	Username string `env:"USERNAME"`
	Password string `env:"PASSWORD"`
	DB       int    `env:"DB,default=0"`
}

type JWTConfig struct {
	AccessSecret  string        `env:"ACCESS_SECRET,default=change-me"`
	RefreshSecret string        `env:"REFRESH_SECRET,default=change-me"`
	AccessTTL     time.Duration `env:"ACCESS_TTL,default=15m"`
	RefreshTTL    time.Duration `env:"REFRESH_TTL,default=168h"`
}

type AppConfig struct {
	AppEnv  AppEnv `env:"APP_ENV,default=production,required"`
	AppUser string `env:"APP_USER,required"`

	HTTP     HttpConfig     `env:"HTTP"`
	Postgres PostgresConfig `env:"PG"`
	Redis    RedisConfig    `env:"RD"`
	JWT      JWTConfig      `env:"JWT"`

	ProxyUrls   string `env:"PROXY_URLS"`
	ProxyURL    string `env:"PROXY_URL,required"`
	ProxyStrict bool   `env:"PROXY_STRICT,default=false,required"`

	Test []int `env:"TEST,required"`
}

func (c *AppConfig) Validate() {
	if !slices.Contains(validAppEnvs, c.AppEnv) {
		panic(fmt.Sprintf("invalid APP_ENV: %s", c.AppEnv))
	}
}
