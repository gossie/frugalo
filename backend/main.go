package main

import (
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/gossie/investing/persistence"
	"github.com/gossie/investing/web"
	_ "github.com/lib/pq"
)

const (
	DEFAULT_PORT = "8080"

	DEFAULT_DB_HOST = "localhost"
	DEFAULT_DB_PORT = "5432"
	DEFAULT_DB_USER = "postgres"
	DEFAULT_DB_NAME = "investing"
)

func main() {
	slog.Info("Starting")

	db := connectToDB()
	defer db.Close()
	slog.Info("db connection established")

	port := getOrDefault("PORT", DEFAULT_PORT)

	server := web.NewServer(persistence.NewStore(db))
	log.Fatal(server.ServeHTTP(port))
}

func connectToDB() *sql.DB {
	dbHost := getOrDefault("DB_HOST", DEFAULT_DB_HOST)
	dbPort := getOrDefault("DB_PORT", DEFAULT_DB_PORT)
	dbUser := getOrDefault("DB_USER", DEFAULT_DB_USER)
	dbName := getOrDefault("DB_NAME", DEFAULT_DB_NAME)
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		panic("no DB_PASSWORD was passed")
	}

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbPort, dbUser, dbPassword, dbName)
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		panic(err)
	}
	return db
}

func getOrDefault(env, defaultValue string) string {
	value := os.Getenv(env)
	if value == "" {
		slog.Info("no %v was set, using default: %v", env, defaultValue)
		value = defaultValue
	}
	return value
}
