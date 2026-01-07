package main

import (
	"fmt"
	"log"
	"os"
	"io"
	"bufio"
	"net"
)

func main() {
	msg, err := os.Open("message.txt")
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}
	defer msg.Close()

	lines := getLinesChannel(msg)

	for line := range lines {
		fmt.Println("read:", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)

	go func () {
		for scanner := bufio.NewScanner(f); scanner.Scan(); {
			ch <- scanner.Text()
		}
		close(ch)
	} ()
	return ch
}

func sandbox() {
	conn, err := net.Listen("tcp", ":8080")
}