package main

import (
	"fmt"
	"net"
)

func StartServer(port string) (ConnWrapper, error) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return ConnWrapper{}, err
	}
	fmt.Println("Waiting for incoming connection...")
	conn, err := ln.Accept()
	if err != nil {
		return ConnWrapper{}, err
	}
	fmt.Println("Connection established with", conn.RemoteAddr())
	return ConnWrapper{conn}, nil
}
