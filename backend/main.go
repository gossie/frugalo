package main

import (
	"fmt"
	"log"

	"github.com/gossie/invest-charts/money"
)

const (
	DEFAULT_PORT      = "8080"
	DEFAULT_BASE_PATH = "/"
)

func main() {
	fmt.Println("Starting")
	server := money.NewServer()
	log.Fatal(server.ServeHTTP(DEFAULT_PORT))
}
