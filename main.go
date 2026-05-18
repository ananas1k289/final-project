package main

import (
	"log"
	"os"
	"strconv"

	"github.com/ananas1k289/final-project/pkg/db"
	"github.com/ananas1k289/final-project/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer db.DB.Close()
	server.Run(envPort())
}

func envPort() int {
	const defaultPort = 7540
	envVal := os.Getenv("TODO_PORT")
	if envVal == "" {
		return defaultPort
	}
	port, err := strconv.Atoi(envVal)
	if err != nil || port <= 0 {
		return defaultPort
	}
	return port
}
