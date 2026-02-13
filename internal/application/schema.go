package application

import (
	"github.com/MomoPi-Dark/boilerplate/internal/usecase"
	"github.com/MomoPi-Dark/boilerplate/pkg/configs"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type APIOptions struct {
	Cfg configs.AppConfig
	Rdb *redis.Client
	Pg  *sqlx.DB

	UserUseCase *usecase.UserUseCase
	AuthUseCase *usecase.AuthUseCase
}
