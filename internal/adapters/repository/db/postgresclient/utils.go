package postgresclient

import "github.com/MomoPi-Dark/boilerplate/pkg/logger"

var log = logger.NewLogger(
	&logger.LoggerConfig{
		TimeFormat: logger.DateTime,
	},
)
