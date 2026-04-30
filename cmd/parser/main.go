package main

import (
	"log"
	"os"

	"datamining-test/internal/app"
	"datamining-test/internal/config"
)

func main() {
	cfg, err := config.ParseFlags(os.Args[1:])
	if err != nil {
		log.Fatalf("config error: %v", err)
	}
	if err := app.Run(cfg); err != nil {
		log.Fatalf("runtime error: %v", err)
	}
}
