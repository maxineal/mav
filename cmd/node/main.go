package main

import (
	"context"
	"log"
	"mav/internal/app"
	"os"
	"os/signal"
	"time"
)

func main() {
	log.Println("MAV storage starting...")

	application, err := app.New()
	if err != nil {
		log.Fatalf("App init failed: %v", err)
	}

	exit := make(chan os.Signal, 1)
	signal.Notify(exit, os.Interrupt)

	go func() {
		if err := application.ApiServer.Listen(application.Config.Listeners.Api); err != nil {
			log.Fatalf("REST API listen failed: %v", err)
		}
	}()

	<-exit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := application.ApiServer.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("REST API shutdown failed: %v", err)
	}

	log.Println("REST API shutdown")
	os.Exit(0)
}
