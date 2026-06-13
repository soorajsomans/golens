package config

import "time"

type Config struct {
	ServerPort   string
	PollInternal time.Duration
}
