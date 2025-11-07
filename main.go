package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatal("Error in listening TCP connection", err)
	}

	defer listener.Close()

	fmt.Println("Listening on port 8000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("Error in accepting connection", err)
		}

		go handleTCPMessages(conn)

	}
}
func handleTCPMessages(conn net.Conn) {
	fmt.Println("Connected to ", conn.RemoteAddr().String())
	defer conn.Close()
	defer fmt.Println("Closing connection", conn.RemoteAddr().String())

	buffer := make([]byte, 1024)

	for {
		bytes_read, err := conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal("Error in reading data", err)
		}

		_, err = conn.Write(buffer[:bytes_read])
		if err != nil {
			log.Fatal("Error in writing data", err)
		}
	}
}
