package main_test

import (
	"testing"

	main "github.com/MomoPi-Dark/boilerplate/cmd/server"
	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
)

func TestRun(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_USER", "test")
	t.Setenv("HTTP_HOST", "localhost")
	t.Setenv("HTTP_PORT", "3500")
	t.Setenv("HTTP_SECRET_KEY", "20")
	t.Setenv("REDIS_HOST", "localhost")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_DB", "1")
	t.Setenv("REDIS_USERNAME", "default")
	t.Setenv("REDIS_PASSWORD", "eenael6ash8Ahl")
	t.Setenv("PROXY_URL", "socks5://host.docker.internal:1080")
	t.Setenv("PROXY_STRICT", "false")

	cfg := configs.Load()

	if err := main.Run(main.MainApp{
		Cfg: &cfg,
		Rdb: nil,
	}); err != nil {
		t.Fatal(err)
	}
}
