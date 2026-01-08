package app

import (
	"flag"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Duration time.Duration
	Tick     time.Duration
}

const (
	defaultDuration = 25
)

func NewConfig() *Config {
	duration := envAsInt("POMODORO_DURATION", defaultDuration)

	cmdDuration := flag.Int("duration", duration, "Pomodoro duration in minutes")
	flag.Parse()

	return &Config{
		Duration: time.Duration(*cmdDuration) * time.Minute,
		Tick:     1 * time.Second,
	}
}

func envAsInt(key string, defaultValue int) int {
	var value int
	if envValue := os.Getenv(key); envValue != "" {
		if intVal, err := strconv.Atoi(envValue); err == nil {
			value = intVal
		} else {
			value = defaultValue
		}
	} else {
		value = defaultValue
	}
	return value
}
