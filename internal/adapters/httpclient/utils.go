package httpclient

import (
	"time"

	"github.com/MomoPi-Dark/boilerplate/pkg/logger"

	"github.com/fatih/color"
)

var (
	log = logger.NewLogger(
		&logger.LoggerConfig{
			TimeFormat:  logger.DateTime,
			Prefix:      "http-request",
			PrefixColor: color.FgHiMagenta,
		},
	)
	clientTimeout = 60 * time.Second
)
