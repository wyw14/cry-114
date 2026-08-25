package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	address := environment("CASTFLOW_ADDR", "127.0.0.1:8080")
	dataDir := environment("CASTFLOW_DATA_DIR", filepath.Join("data", "castflow"))
	webDir := environment("CASTFLOW_WEB_DIR", "web")
	runtime, err := BuildRuntime(dataDir, webDir)
	if err != nil {
		log.Fatal(err)
	}
	service, err := NewHTTPService(address, runtime)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("CastFlow listening on %s", service.Address())
	errors := make(chan error, 1)
	go func() {
		errors <- service.ListenAndServe()
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errors:
		if err != nil {
			log.Fatal(err)
		}
	case <-signals:
		if err := runtime.SaveSnapshot(); err != nil {
			log.Print(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := service.Shutdown(ctx); err != nil {
			log.Fatal(err)
		}
	}
}

func environment(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
