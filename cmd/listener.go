package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/cvartan/awakener/pkg/logger"
)

type Listener struct {
	Launchers *VMLauncherRepo
}

func (l *Listener) Listen(ctx context.Context, udpPort int) error {
	log := logger.New(LogLevel, "listener")

	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%s", strconv.Itoa(udpPort)))
	if err != nil {
		return fmt.Errorf("listener can't start with error: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("start udp server error: %v", err)
	}
	defer conn.Close()

	buf := make([]byte, 4096)

	go func() {
		log.Info(fmt.Sprintf("start listening on port %d", udpPort))

		for {
			n, raddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				log.Info(fmt.Sprintf("reading error from socket: %v", err))
				continue
			}

			log.Info(fmt.Sprintf("got data from address %s %d bytes", raddr, n))
			mac, err := ExtractMacAddress(buf[:n])
			if err != nil {
				log.Error(fmt.Errorf("can't get mac address with error: %v", err))
				continue
			}

			log.Info(fmt.Sprintf("got mac-address: %s", mac))

			if launcher, ok := l.Launchers.VMLaunchers[mac]; ok {
				log.Info(fmt.Sprintf("found vm: %s", launcher.VMId))
				err := launcher.Start(ctx)
				if err != nil {
					log.Error(fmt.Errorf("start vm %s with error: %v", launcher.VMId, err))
					continue
				}
			}

		}
	}()

	<-ctx.Done()

	log.Info("listener is done!")

	os.Exit(0)

	return nil
}
