package server

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func Run(filepath string) error {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		return fmt.Errorf("failed to listen:", err)
	}

	defer listener.Close()

	for {
		// TCP requires a handshake when UDP does not
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %s", err)
			continue
		} else {
			log.Print("accepted connection")
		}

		message := getLinesChannel(conn)

		for line := range message {
			fmt.Printf("%s\n", line)
		}

	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)
		defer closeConnection(f)

		var builder strings.Builder
		for {
			var buf [8]byte
			n, err := f.Read(buf[:])
			if errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				log.Printf("error: %s", err)
				break
			}
			builder.Write(buf[:n])
		}
		for _, line := range strings.Split(builder.String(), "\n") {
			out <- line
		}
	}()

	return out
}

func closeConnection(conn io.ReadCloser) {
	conn.Close()
	log.Println("connection has been closed")
}
