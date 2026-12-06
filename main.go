package main

import (
	"flag"
	"net"
)

type chatClient struct {
	devModeEnabled bool
	socket         net.Conn
	data           Peer
	peers          []Peer
}

func main() {
	var client chatClient
	client.init()
}

func (c *chatClient) init() {

	// Code to parse dev mode flag
	devModePtr := flag.Bool("dev", false, "enable dev mode")
	flag.Parse()
	c.devModeEnabled = *devModePtr

	// Get ports that this client will communicate on
	var myPort int
	if c.devModeEnabled {
		myPort = GetSocketPort(int(DEV_MODE)) // dev mode ports (multiple clients on same host)
	} else {
		myPort = GetSocketPort(int(USER_MODE)) // non-dev mode ports (same across clients, one pair)
	}

	// Finalize user data (name and nonce)
	//c.data = Peer{GetUsername(), GenerateNonce(), myPort}

	// Goroutine for managing peer announcements
	for {

	}
}
