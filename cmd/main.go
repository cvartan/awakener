package main

import (
	"context"
	"flag"
	"os"

	"github.com/cvartan/awakener/pkg/logger"
)

var LogLevel int

func main() {
	var (
		udpPort    int
		sourcePath string
		help       bool
	)

	flag.IntVar(&udpPort, "port", 9, "set different udp port (default - 9)")
	flag.StringVar(&sourcePath, "source", "vm.json", "set path to file with virtual machines to be awake")
	flag.IntVar(&LogLevel, "log-level", int(logger.INFO), "define level for logging (0-CRITICAL, 1-ERROR, 2-WARNING, 3-INFO, 4-DEBUG) \n default:3 (INFO)")
	flag.BoolVar(&help, "help", false, "show usage")

	flag.Parse()

	if help {
		flag.Usage()
		os.Exit(0)
	}

	l := logger.New(LogLevel, "main")

	launchers, err := NewVMLaunchersFromJson(sourcePath)
	if err != nil {
		l.Fatal(err)
	}

	listener := &Listener{
		Launchers: launchers,
	}

	err = listener.Listen(context.Background(), udpPort)
	if err != nil {
		l.Fatal(err)
	}
}
