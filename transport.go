package main

import (
	"net"
	"strconv"
)

func testTCPHandshake(dest string, port int) bool {
	target := dest + ":" + strconv.Itoa(port)
	conn, err := net.Dial("tcp", target)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
