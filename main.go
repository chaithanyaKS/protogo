package main

import (
	"fmt"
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
	defer conn.Close()

	buffer := make([]byte, 1024)

	for {
		bytes_read, err := conn.Read(buffer)
		if err != nil {
			log.Fatal("Error in reading data")
		}
		fmt.Println("data received: ", string(buffer[:bytes_read]))
		conn.Write(buffer[:bytes_read])
	}

}
