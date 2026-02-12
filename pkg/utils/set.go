package utils

import (
	"os"
	"os/signal"
	"time"
)

// SetTimeout runs the callback function once after the specified duration.
func SetTimeout(duration time.Duration, callback func()) {
	go func() {
		time.Sleep(duration)
		callback()
	}()
}

// SetInterval runs the callback function at the specified interval duration.
// It listens for OS interrupt signals to stop the ticker.
func SetInterval(interval time.Duration, callback func()) {
	ticker := time.NewTicker(interval)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)

	go func() {
		for {
			select {
			case <-ticker.C:
				callback()
			case <-quit:
				ticker.Stop()
				return
			}
		}
	}()
}
