package main

import (
	"fmt"

	"github.com/gossie/invest-charts/money"
)

const (
	DEFAULT_PORT      = "8080"
	DEFAULT_BASE_PATH = "/"
)

func main() {
	fmt.Println("Starting")
	server := money.NewServer()
	server.ServeHTTP(DEFAULT_PORT)
	fmt.Println("Finished")
}
