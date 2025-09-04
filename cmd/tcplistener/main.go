package main

import (
	"log"

	"github.com/grantwforsythe/my-http/cmd/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatalf("error: %s", err)
	}
}
