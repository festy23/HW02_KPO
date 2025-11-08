package main

import (
	"context"
	"log"
	"os"

	"hw02_kpo/infrastructure/container"
)

func main() {
	ctx := context.Background()

	di, err := container.New(ctx)
	if err != nil {
		log.Fatalf("failed to initialise application: %v", err)
	}
	defer func() {
		if err := di.Close(); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	if err := di.App().Run(ctx, os.Args[1:]); err != nil {
		log.Fatalf("command failed: %v", err)
	}
}

