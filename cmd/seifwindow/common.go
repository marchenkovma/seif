package main

import "time"

var version = "dev" // задаёт сборка

const (
	lockAfter = 5 * time.Minute
	clipFor   = 20 * time.Second
)
