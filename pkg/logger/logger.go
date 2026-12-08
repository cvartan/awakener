package logger

import (
	"fmt"
	"log"
	"os"
)

type LogLevel int

const (
	CRITICAL LogLevel = iota
	ERROR
	WARNING
	INFO
	DEBUG
)

type Logger struct {
	level  int
	logger *log.Logger
}

func New(level int, name string) *Logger {
	return &Logger{
		level:  level,
		logger: log.New(os.Stdout, name, log.Ldate|log.Ltime|log.Lmsgprefix),
	}
}

func NewToFile(level int, name string, file string) *Logger {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		panic(fmt.Sprintf("can't open log file %s", file))
	}

	return &Logger{
		level:  level,
		logger: log.New(f, name, log.Ldate|log.Ltime|log.Lmsgprefix),
	}
}

func (l *Logger) Error(err error) {
	if l.level > 0 {
		l.logger.Printf(" ERROR: %v", err)
	}
}

func (l *Logger) Fatal(err error) {
	l.logger.Fatalf(" FATAL: %v", err)
}

func (l *Logger) Warning(msg string) {
	if l.level > 1 {
		l.logger.Printf(" WARN : %s", msg)
	}
}

func (l *Logger) Info(msg string) {
	if l.level > 2 {
		l.logger.Printf(" INFO : %s", msg)
	}
}

func (l *Logger) Debug(msg string, params ...string) {
	if l.level > 3 {
		l.logger.Printf(" DEBUG: %s %v", msg, params)
	}
}
