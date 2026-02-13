package main

import (
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/MomoPi-Dark/boilerplate/internal/adapters/repository/db/postgresclient"
	rd "github.com/MomoPi-Dark/boilerplate/internal/adapters/repository/db/redisclient"
	"github.com/MomoPi-Dark/boilerplate/internal/application"
	"github.com/MomoPi-Dark/boilerplate/internal/usecase"
	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
	"github.com/MomoPi-Dark/boilerplate/pkg/logger"
	"github.com/MomoPi-Dark/boilerplate/pkg/utils"

	"github.com/fatih/color"
)

var log = logger.NewLogger(
	&logger.LoggerConfig{
		TimeFormat:  logger.DateTime,
		Prefix:      "main",
		PrefixColor: color.FgCyan,
	},
)

type MainApp struct {
	Cfg *configs.AppConfig
	Rdb *redis.Client
	Pg  *sqlx.DB
}

func main() {
	cfg := configs.Load()

	log.With(
		map[string]any{
			"App Env": cfg.AppEnv,
		},
	).Info("Configuration Loaded")

	// DB Connect

	rdb, err := rd.New(&cfg)
	if err != nil {
		log.Fatal(err, "Failed to connect to Redis")
	}

	pg, err := postgresclient.New(&cfg)
	if err != nil {
		log.Fatal(err, "Failed to connect to Postgres")
	}

	// End DB Connect

	if err := Run(MainApp{
		Cfg: &cfg,
		Rdb: rdb,
		Pg:  pg,
	}); err != nil {
		log.Warn(err.Error())
	}

	utils.Graceful(
		utils.WithCallback(
			func() {
				_ = rdb.Close()
				log.Info("Redis connection closed")
				_ = pg.Close()
				log.Info("Postgres connection closed")

				log.Info("Shutting down server...")
			},
		),
	)
}

func Run(app MainApp) error {
	userUseCase := usecase.NewUserUseCase(app.Pg)

	jwtGen := usecase.NewJWTGenerator(
		app.Cfg.JWT.AccessSecret,
		app.Cfg.JWT.RefreshSecret,
		"boilerplate",
	)
	authUseCase := usecase.NewAuthUseCase(app.Pg, app.Rdb, jwtGen)
	if app.Cfg.JWT.AccessTTL > 0 {
		authUseCase.AccessTokenTTL = app.Cfg.JWT.AccessTTL
	}
	if app.Cfg.JWT.RefreshTTL > 0 {
		authUseCase.RefreshTokenTTL = app.Cfg.JWT.RefreshTTL
	}

	application.NewServer(&application.APIOptions{
		Cfg:         *app.Cfg,
		Rdb:         app.Rdb,
		Pg:          app.Pg,
		UserUseCase: userUseCase,
		AuthUseCase: authUseCase,
	})

	return nil
}
