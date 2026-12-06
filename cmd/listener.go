package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
)

type Listener struct {
	Launchers *VMLauncherRepo
}

func (l *Listener) Listen(ctx context.Context, udpPort int) error {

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
		log.Printf("start listening on port %d", udpPort)

		for {
			n, raddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				log.Printf("reading error from socket: %v", err)
				continue
			}

			log.Printf("got data from address %s %d bytes", raddr, n)
			mac, err := ExtractMacAddress(buf[:n])
			if err != nil {
				log.Printf("can't get mac address with error: %v", err)
				continue
			}

			log.Printf("got mac-address: %s", mac)

			if launcher, ok := l.Launchers.VMLaunchers[mac]; ok {
				log.Printf("found vm: %s", launcher.VMId)
				err := launcher.Start(ctx)
				if err != nil {
					log.Printf("start vm %s with error: %v", launcher.VMId, err)
					continue
				}

				log.Printf("vm id %s is started", launcher.VMId)
			}

		}
	}()

	<-ctx.Done()

	os.Exit(0)

	return nil
}
