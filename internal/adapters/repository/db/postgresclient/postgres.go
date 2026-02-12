package postgresclient

import (
	"net/url"
	"time"

	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
	"github.com/MomoPi-Dark/boilerplate/pkg/utils"
	"github.com/fatih/color"
	"github.com/jmoiron/sqlx"

	_ "github.com/lib/pq"
)

func New(cfg *configs.AppConfig) (*sqlx.DB, error) {
	log = log.WithPrefix("pg").WithPrefixColor(color.FgHiBlue)

	addr := utils.GetAddress(cfg.Postgres.Host, cfg.Postgres.Port)

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Postgres.Username, cfg.Postgres.Password),
		Host:   addr.String(),
		Path:   cfg.Postgres.Database,
	}

	q := u.Query()
	if cfg.Postgres.SSLMode != "" {
		q.Set("sslmode", cfg.Postgres.SSLMode)
	}
	if cfg.Postgres.ConnectTimeout > 0 {
		q.Set("connect_timeout", utils.IntToStr(cfg.Postgres.ConnectTimeout))
	}
	u.RawQuery = q.Encode()

	dsn := u.String()

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Errorf("Failed to connect to Postgres: %v", err)
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Errorf("Postgres ping failed: %v", err)
		return nil, err
	}

	log.With(map[string]any{
		"host": addr.String(),
		"db":   cfg.Postgres.Database,
	}).Info("Connecting to Postgres")

	return db, nil
}
