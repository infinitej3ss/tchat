package main

import (
    "fmt"
	"net"
)

func main(){

	//1. Discover local subnet

	interfaces, _ := net.Interfaces()
	fmt.Println(interfaces)

}
