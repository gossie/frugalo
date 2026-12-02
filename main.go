package main

import (
	"embed"
	"fmt"

	"github.com/gossie/invest-charts/money"
)

const (
	DEFAULT_PORT      = "8080"
	DEFAULT_BASE_PATH = "/"
)

//go:embed assets/*
var assets embed.FS

//go:embed templates/*
var htmlTemplates embed.FS

func main() {
	fmt.Println("Starting")
	server := money.NewServer(assets, htmlTemplates, DEFAULT_BASE_PATH)
	server.ServeHTTP(DEFAULT_PORT)
	fmt.Println("Finished")
}
