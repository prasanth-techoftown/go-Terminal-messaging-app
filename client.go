package main

import (
	"fmt"
	"net"
)

type ConnWrapper struct {
	Conn net.Conn
}

func StartClient(ip, port string) (ConnWrapper, error) {
	addr := ip + ":" + port
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return ConnWrapper{}, err
	}
	fmt.Println("Connected to", addr)
	return ConnWrapper{conn}, nil
}
