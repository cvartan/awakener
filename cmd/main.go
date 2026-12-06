package main

import (
	"context"
	"flag"
	"log"
)

var (
	UDPPort    int
	SourcePath string
)

func main() {
	flag.IntVar(&UDPPort, "port", 9, "set different udp port (default - 9)")
	flag.StringVar(&SourcePath, "source", "vm.json", "set path to file with virtual machines to be awake")
	flag.Parse()

	launchers, err := NewVMLaunchersFromJson(SourcePath)
	if err != nil {
		log.Fatalf("can't get VM list with error: %v", err)
	}

	listener := &Listener{
		Launchers: launchers,
	}

	err = listener.Listen(context.Background(), UDPPort)
	if err != nil {
		log.Fatalf("program closed with error: %v", err)
	}
}
