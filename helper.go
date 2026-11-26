package main

import (
	"fmt"
	"math/rand"
	"net"
	"strconv"
	"time"
)

type appMode int

const (
	DEV_MODE appMode = iota
	USER_MODE
)

const shortTickInterval = time.Millisecond * 500
const longTickInterval = time.Second * 5

type PeerState struct {
	name  string
	nonce int32
}

type Peer struct {
	state  PeerState
	ip     string
	port   int
	socket net.Conn
}

func GetUsername() string {
	name := "client" + strconv.Itoa(int(rand.Int31()%100))
	return name
}

func GenerateNonce() int32 {
	return rand.Int31()
}

// Accepts 0 for normal mode, 1 for dev mode
func GetSocketPort(n int) int {
	if n == int(DEV_MODE) {

		// TODO: detect socket pairs that are already in use

		return 49203
	}

	return 49201
}

func (c chatClient) Init() {

	//c.Tick() // function that handles tick-related behavior
}

// func (c chatClient) Tick() {

// 	// Trigger short tick every 500ms
// 	go func() {
// 		ticker := time.NewTicker(shortTickInterval)

// 		for range ticker.C {
// 			c.Beat()
// 			fmt.Println("Short tick!")
// 		}
// 	}()

// 	// Trigger long tick every 5s
// 	go func() {
// 		ticker := time.NewTicker(longTickInterval)

// 		for range ticker.C {
// 			c.Announce()
// 			fmt.Println("Long tick!")
// 		}
// 	}()
// }

func (c *chatClient) Announce() {

}

func (c *chatClient) Beat() {

}

func isPortAvailable(port int) bool {

	address := fmt.Sprintf(":%d", port)

	// Try to listen on the port
	ln, err := net.Listen("tcp", address)
	if err != nil {
		// If there is an error, the port is likely in use
		return false
	}

	// If successful, close the listener so others (or you) can use it
	ln.Close()

	return true

}
