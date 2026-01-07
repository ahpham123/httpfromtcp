package main

import (
	"fmt"
	"log"
	"io"
	"bufio"
	"net"
)

func main() {
	conn, err := net.Listen("tcp", ":42069")
	defer conn.Close()
	if err != nil {
		log.Fatalf("Failed to listen on port 42069: %v", err)
	}
	for {
		msg, err := conn.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}
		fmt.Println("Accepted connection from", msg.RemoteAddr())
		lines := getLinesChannel(msg)
		for line := range lines {
			fmt.Println(line)
		}
		msg.Close()
		fmt.Println("Closed connection from", msg.RemoteAddr())
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)

	go func () {
		for scanner := bufio.NewScanner(f); scanner.Scan(); {
			ch <- scanner.Text()
		}
		f.Close()
		close(ch)
	} ()
	return ch
}