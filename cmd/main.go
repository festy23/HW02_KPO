package main

import (
	"context"
	"log"

	console "hw02_kpo/infrastructure/console"
)

func main() {
	ctx := context.Background()

	app, err := console.NewApp(ctx)
	if err != nil {
		log.Fatalf("failed to initialise application: %v", err)
	}
	defer func() {
		if err := app.Close(); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	app.Run(ctx)
}
