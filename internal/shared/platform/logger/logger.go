package sharedlogger

import (
	"log"
	"os"
)

type Logger struct {
	*log.Logger
}

func New() *Logger {
	return &Logger{
		log.New(os.Stdout, "HTTP: ", log.LstdFlags),
	}
}
