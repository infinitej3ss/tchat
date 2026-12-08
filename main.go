package main

import (
	"net"
	"golang.org/x/net/ipv4"
)

type ChatClient {

}

type Message struct {
	Type string `json:"type"`
	ID string `json:"id"`
	Port int `json:"port"`
}

const groupAddr = "239.255.42.99:60640"

func main() {

	// 1. Join multicast group
	addr, err := net.ResolveUDPAddr("udp4", groupAddr)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Send announcements to group
	

	// 3. Receive announcements from peers


	// 4. Add peer to data structure


	// 5. Send periodic messages to peers
}
