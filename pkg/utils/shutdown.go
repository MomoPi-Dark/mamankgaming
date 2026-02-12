package utils

import (
	"os"
	"os/signal"
)

type ExitOptions func(*exitOptions)
type exitOptions struct {
	callback func()
}

func WithCallback(cb func()) ExitOptions {
	return func(e *exitOptions) {
		e.callback = cb
	}
}

func Graceful(opts ...ExitOptions) {
	options := &exitOptions{}

	for _, opt := range opts {
		opt(options)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	if options.callback != nil {
		options.callback()
	}
}
